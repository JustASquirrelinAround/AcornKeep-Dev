package main

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Use only the installed system tools. No PATH lookup, shell or inherited
// package-manager configuration from the directory being documented.
func packageChecker() func(string) string {
	regular := func(path string) bool {
		info, err := os.Stat(path)
		return err == nil && info.Mode().IsRegular()
	}
	const dpkg = "/usr/bin/dpkg-query"
	const rpm = "/usr/bin/rpm"
	deb := regular(dpkg) && regular("/var/lib/dpkg/status")
	redhat := regular(rpm) && (regular("/usr/lib/sysimage/rpm/rpmdb.sqlite") || regular("/var/lib/rpm/rpmdb.sqlite") || regular("/var/lib/rpm/Packages"))
	query := func(path string) string {
		if deb == redhat || strings.ContainsAny(path, "*?[]\\%\r\n") {
			return "unknown"
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		var cmd *exec.Cmd
		if deb {
			cmd = exec.CommandContext(ctx, dpkg, "-S", "--", path)
		} else {
			cmd = exec.CommandContext(ctx, rpm, "--noplugins", "-qf", "--", path)
		}
		cmd.Dir = "/"
		cmd.Env = []string{"LC_ALL=C", "PATH=/usr/bin:/bin", "HOME=/nonexistent"}
		var diagnostics limitedMessage
		cmd.Stderr = &diagnostics
		err := cmd.Run()
		if err == nil {
			return "packaged"
		}
		if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 1 {
			msg := string(diagnostics)
			if deb && strings.Contains(msg, "no path found matching pattern") || redhat && msg == "" {
				return "unowned"
			}
		}
		return "unknown"
	}
	// On merged /usr Debian installations the database may still name /bin/foo.
	return func(path string) string {
		status := query(path)
		if deb && status == "unowned" && (strings.HasPrefix(path, "/usr/bin/") || strings.HasPrefix(path, "/usr/sbin/")) {
			alias := strings.TrimPrefix(path, "/usr")
			dir := "/" + strings.Split(alias[1:], "/")[0]
			if target, err := os.Readlink(dir); err == nil && filepath.Join("/", target) == "/usr"+dir {
				return query(alias)
			}
		}
		return status
	}
}

// Retain only enough local diagnostics to distinguish 'not owned' from
// a broken package database. Never print package-manager output.
type limitedMessage []byte

func (m *limitedMessage) Write(b []byte) (int, error) {
	*m = append(*m, b[:min(len(b), 512-len(*m))]...)
	return len(b), nil
}

// Block network mounts and automounters before walking into their directories.
func (s *linuxScanner) mounts() {
	s.blocked = []string{"/dev", "/proc", "/sys", "/run"}
	f, err := os.Open(filepath.Join(s.root, "proc/self/mountinfo"))
	if err != nil {
		return
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		before, after, ok := strings.Cut(lines.Text(), " - ")
		left, right := strings.Fields(before), strings.Fields(after)
		if !ok || len(left) < 5 || len(right) == 0 {
			continue
		}
		switch right[0] {
		case "nfs", "nfs4", "autofs", "cifs", "smb3", "ceph", "9p", "afs", "davfs", "fuse", "glusterfs":
		default:
			if !strings.HasPrefix(right[0], "fuse.") {
				continue
			}
		}
		mount := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, "\\").Replace(left[4])
		s.blocked = append(s.blocked, mount)
	}
}

// Read local accounts directly to avoid network-backed user lookups.
func (s *linuxScanner) homes() []string {
	var homes []string
	f, err := s.open("/etc/passwd", false)
	if err == nil {
		defer f.Close()
		lines := bufio.NewScanner(io.LimitReader(f, 4<<20))
		for lines.Scan() {
			fields := strings.Split(lines.Text(), ":")
			if len(fields) != 7 || !utf8.ValidString(lines.Text()) {
				continue
			}
			uid, err := strconv.ParseUint(fields[2], 10, 32)
			if err != nil {
				continue
			}
			if strings.TrimSpace(fields[0]) != "" && len(fields[0]) <= 255 {
				s.owners[uint32(uid)] = fields[0]
			}
			if (uid == 0 || int(uid) == os.Getuid() || uid >= 1000 && uid != 65534) && filepath.IsAbs(fields[5]) && fields[5] != "/" {
				homes = append(homes, fields[5])
			}
		}
	}
	if s.root == "/" {
		if home, err := os.UserHomeDir(); err == nil && filepath.IsAbs(home) {
			homes = append(homes, home)
		}
	}
	slices.Sort(homes)
	return slices.Compact(homes)
}

func (s *linuxScanner) directory(path string, visit func(string, bool)) {
	if s.err != nil {
		return
	}
	dir, err := s.open(path, true)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			s.issue(path, skipReason(err), "")
		}
		return
	}
	defer dir.Close()
	entries, err := dir.ReadDir(10001)
	if len(entries) > 10000 {
		s.err = errors.New("A scan directory exceeds 10,000 entries. No file was written.")
		return
	}
	if err != nil && err != io.EOF {
		s.issue(path, "unreadable", "")
		return
	}
	slices.SortFunc(entries, func(a, b os.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	for _, d := range entries {
		if s.err != nil {
			return
		}
		if strings.HasPrefix(d.Name(), ".") {
			continue
		}
		child := filepath.Join(path, d.Name())
		visit(child, d.IsDir())
	}
}

func (s *linuxScanner) units(path string) {
	s.directory(path, func(file string, dir bool) {
		switch {
		case strings.HasSuffix(file, ".timer"):
			s.capture(file, "Scheduled job", "", false)
		case strings.HasSuffix(file, ".service"):
			s.capture(file, "Service", "", false)
		case strings.HasSuffix(file, ".timer.d"), strings.HasSuffix(file, ".service.d"), filepath.Base(file) == "service.d", filepath.Base(file) == "timer.d":
			s.directory(file, func(conf string, _ bool) {
				if strings.HasSuffix(conf, ".conf") {
					s.capture(conf, "Config change", "", false)
				}
			})
		case dir && (strings.HasSuffix(file, ".wants") || strings.HasSuffix(file, ".requires")):
			s.directory(file, func(child string, _ bool) {
				if strings.HasSuffix(child, ".service") || strings.HasSuffix(child, ".timer") {
					s.capture(child, "Config change", "", false)
				}
			})
		}
	})
}

func (s *linuxScanner) collect() {
	defer s.groupFiles()
	s.mounts()
	homes := s.homes()
	s.units("/etc/systemd/system")
	for _, home := range homes {
		s.units(filepath.Join(home, ".config/systemd/user"))
	}
	s.capture("/etc/crontab", "Scheduled job", "", true)
	for _, dir := range []string{"/etc/cron.d", "/etc/cron.hourly", "/etc/cron.daily", "/etc/cron.weekly", "/etc/cron.monthly", "/var/spool/cron", "/var/spool/cron/crontabs"} {
		s.directory(dir, func(file string, isDir bool) {
			if !isDir {
				s.capture(file, "Scheduled job", "", false)
			}
		})
	}
	s.currentCrontab()
	for _, dir := range []string{"/usr/local/bin", "/usr/local/sbin"} {
		s.directory(dir, func(file string, isDir bool) {
			if !isDir {
				s.capture(file, "Script", "", false)
			}
		})
	}
}

// Many cron installations hide the spool directory from its users. In that
// case ask the installed scheduler for just the caller's own table.
func (s *linuxScanner) currentCrontab() {
	if s.root != "/" || os.Getuid() == 0 || s.err != nil {
		return
	}
	name := s.owners[uint32(os.Getuid())]
	if name == "" || s.seen["/var/spool/cron/"+name] || s.seen["/var/spool/cron/crontabs/"+name] {
		return
	}
	_, a := s.skipped["unreadable\x00/var/spool/cron"]
	_, b := s.skipped["unreadable\x00/var/spool/cron/crontabs"]
	if !a && !b {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/crontab", "-l")
	cmd.Dir = "/"
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C"}
	r, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return
	}
	data, err := io.ReadAll(io.LimitReader(r, fileLimit+1))
	r.Close()
	done := cmd.Wait()
	label := "crontab:" + name
	if len(data) > fileLimit {
		s.issue(label, "too_large", "")
		return
	}
	if err == nil && done == nil && len(data) > 0 {
		s.addFile(label, "Scheduled job", "", "unowned", name, "", data, false)
	}
}
