package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

const (
	fileLimit      = 1 << 20
	scanLimit      = 8 << 20
	maxSuggestions = 1000
	maxIssues      = 5000
)

type scanReport struct {
	Format      string       `json:"format"`
	Version     int          `json:"version"`
	ScannedAt   string       `json:"scanned_at"`
	Machine     scanMachine  `json:"machine"`
	Files       []scanFile   `json:"files"`
	Suggestions []suggestion `json:"suggestions"`
	Issues      []scanIssue  `json:"issues"`
}

type scanMachine struct {
	Hostname string `json:"hostname"`
	Platform string `json:"platform"`
}

type scanFile struct {
	ID       string `json:"id"`
	Path     string `json:"path"`
	Contents string `json:"contents"`
	Owner    string `json:"owner,omitempty"`
	Mode     string `json:"mode,omitempty"`
	Package  string `json:"package"`
}

type suggestion struct {
	Title string   `json:"title"`
	Type  string   `json:"type"`
	Files []string `json:"files"`
}

type scanIssue struct {
	Path   string   `json:"path"`
	Reason string   `json:"reason"`
	Files  []string `json:"files,omitempty"`
}

func runScan(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("scan", flag.ContinueOnError)
	flags.SetOutput(out)
	flags.Usage = func() {
		fmt.Fprintln(out, "Usage: acornkeep scan --output scan.json\nRead local Linux jobs and scripts. Choose a new file in a private folder. The file may contain passwords.")
	}
	output := flags.String("output", "", "New scan file")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return errors.New("Check the scan options with acornkeep scan --help.")
	}
	if flags.NArg() != 0 || strings.TrimSpace(*output) == "" {
		return errors.New("Choose a new file with acornkeep scan --output scan.json.")
	}
	if _, err := os.Lstat(*output); err == nil {
		return errors.New("The output already exists. Choose a new filename.")
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("Check the output path: %w", err)
	}
	host, err := os.Hostname()
	if err != nil || strings.TrimSpace(host) == "" || !utf8.ValidString(host) {
		return errors.New("Could not read the local hostname.")
	}
	fmt.Fprintln(out, "Keep the scan private. It may contain passwords, tokens or private keys.")
	s := newScanner("/", host, packageChecker())
	s.collect()
	data, err := s.encode()
	if err != nil {
		return err
	}
	if err = writeScan(*output, data); err != nil {
		return err
	}
	unknown := 0
	for _, f := range s.report.Files {
		if f.Package == "unknown" {
			unknown++
		}
	}
	fmt.Fprintf(out, "Scan saved. Files included: %d. Issues: %d. Unknown package ownership: %d.\n", len(s.report.Files), len(s.report.Issues), unknown)
	return nil
}

// Do not truncate a previous scan or follow a link at the destination.
func writeScan(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		return errors.New("The output already exists. Choose a new filename.")
	}
	if err != nil {
		return fmt.Errorf("Could not create the scan file: %w", err)
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		if cleanup := os.Remove(path); cleanup != nil {
			return errors.New("Writing failed. Remove the incomplete scan file.")
		}
		return fmt.Errorf("Could not save the scan: %w", err)
	}
	return nil
}

type linuxScanner struct {
	root      string
	report    scanReport
	ownership func(string) string
	owners    map[uint32]string
	seen      map[string]bool
	skipped   map[string]int
	blocked   []string
	size      int
	err       error
}

func newScanner(root, host string, ownership func(string) string) *linuxScanner {
	return &linuxScanner{
		root: root, ownership: ownership, owners: map[uint32]string{}, seen: map[string]bool{}, skipped: map[string]int{},
		report: scanReport{
			Format: "acornkeep.scan", Version: 1,
			ScannedAt: time.Now().UTC().Format(time.RFC3339),
			Machine:   scanMachine{host, "Linux"},
			Files:     []scanFile{}, Suggestions: []suggestion{}, Issues: []scanIssue{},
		},
	}
}

func (s *linuxScanner) encode() ([]byte, error) {
	if s.err != nil {
		return nil, s.err
	}
	data, err := json.Marshal(s.report)
	if err != nil {
		return nil, err
	}
	if len(data)+1 > scanLimit {
		return nil, errors.New("Scan exceeds the 8 MiB output limit. No file was written.")
	}
	return append(data, '\n'), nil
}

func (s *linuxScanner) issue(path, reason, ref string) {
	if s.err != nil {
		return
	}
	if !utf8.ValidString(path) || len(path) > 4096 {
		s.err = errors.New("A source path cannot be represented in the scan format. No file was written.")
		return
	}
	key := reason + "\x00" + path
	idx, ok := s.skipped[key]
	if !ok {
		if len(s.report.Issues) >= maxIssues {
			s.err = errors.New("More than 5,000 issues. No file was written.")
			return
		}
		idx = len(s.report.Issues)
		s.skipped[key] = idx
		s.report.Issues = append(s.report.Issues, scanIssue{Path: path, Reason: reason})
	}
	issue := &s.report.Issues[idx]
	if ref != "" && !slices.Contains(issue.Files, ref) {
		issue.Files = append(issue.Files, ref)
	}
}

// Reject links in every component. Pin each parent while opening its child.
// A FIFO in a scan directory must never block the scan.
func (s *linuxScanner) open(path string, dir bool) (*os.File, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || path == "/" {
		return nil, unix.EINVAL
	}
	for _, mount := range s.blocked {
		if path == mount || strings.HasPrefix(path, mount+"/") {
			return nil, unix.EACCES
		}
	}
	fd, err := unix.Open(s.root, unix.O_PATH|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	parts := strings.Split(path[1:], "/")
	for i, component := range parts {
		// Intermediate directories are opened with O_PATH so search permission suffices.
		flags := unix.O_NOFOLLOW | unix.O_CLOEXEC | unix.O_NONBLOCK | unix.O_NOCTTY
		if i < len(parts)-1 {
			flags |= unix.O_PATH
		} else {
			var entry unix.Stat_t
			if e := unix.Fstatat(fd, component, &entry, unix.AT_SYMLINK_NOFOLLOW); e != nil {
				unix.Close(fd)
				return nil, e
			}
			kind := entry.Mode & unix.S_IFMT
			if kind == unix.S_IFLNK {
				unix.Close(fd)
				return nil, unix.ELOOP
			}
			if dir && kind != unix.S_IFDIR || !dir && kind != unix.S_IFREG {
				unix.Close(fd)
				return nil, unix.EINVAL
			}
		}
		next, e := unix.Openat(fd, component, flags, 0)
		unix.Close(fd)
		if e != nil {
			return nil, e
		}
		fd = next
		var st unix.Stat_t
		if e = unix.Fstat(fd, &st); e != nil || st.Mode&unix.S_IFMT == unix.S_IFLNK {
			unix.Close(fd)
			if e != nil {
				return nil, e
			}
			return nil, unix.ELOOP
		}
	}
	f := os.NewFile(uintptr(fd), path)
	info, err := f.Stat()
	if err != nil || (dir && !info.IsDir()) || (!dir && !info.Mode().IsRegular()) {
		f.Close()
		if err != nil {
			return nil, err
		}
		return nil, unix.EINVAL
	}
	return f, nil
}

func skipReason(err error) string {
	switch {
	case errors.Is(err, unix.ELOOP):
		return "link"
	case errors.Is(err, unix.EINVAL), errors.Is(err, unix.ENXIO):
		return "binary"
	default:
		return "unreadable"
	}
}

func (s *linuxScanner) capture(path, kind, ref string, optional bool) {
	if s.err != nil {
		return
	}
	if s.seen[path] {
		if ref != "" {
			for _, reason := range []string{"link", "binary", "too_large", "unreadable", "packaged", "unclear", "limit"} {
				if _, ok := s.skipped[reason+"\x00"+path]; ok {
					s.issue(path, reason, ref)
					break
				}
			}
		}
		return
	}
	s.seen[path] = true
	if len(s.report.Files) >= maxSuggestions {
		s.issue(path, "limit", ref)
		return
	}
	f, err := s.open(path, false)
	if err != nil {
		if !optional || !errors.Is(err, os.ErrNotExist) {
			s.issue(path, skipReason(err), ref)
		} else {
			delete(s.seen, path)
		}
		return
	}
	defer f.Close()
	pkg := s.ownership(path)
	if pkg == "packaged" {
		s.issue(path, pkg, ref)
		return
	}
	var stat unix.Stat_t
	if unix.Fstat(int(f.Fd()), &stat) != nil {
		s.issue(path, "unreadable", ref)
		return
	}
	if stat.Size > fileLimit {
		s.issue(path, "too_large", ref)
		return
	}
	data, err := io.ReadAll(io.LimitReader(f, fileLimit+1))
	if err != nil {
		s.issue(path, "unreadable", ref)
		return
	}
	owner := s.owners[stat.Uid]
	if owner == "" {
		owner = strconv.FormatUint(uint64(stat.Uid), 10)
	}
	s.addFile(path, kind, ref, pkg, owner, fmt.Sprintf("%04o", stat.Mode&07777), data, stat.Mode&0111 != 0)
}

func (s *linuxScanner) addFile(path, kind, ref, pkg, owner, mode string, data []byte, executable bool) {
	if len(s.report.Files) >= maxSuggestions {
		s.issue(path, "limit", ref)
		return
	}
	if len(data) > fileLimit {
		s.issue(path, "too_large", ref)
		return
	}
	if !utf8.Valid(data) || slices.Contains(data, byte(0)) {
		s.issue(path, "binary", ref)
		return
	}
	text := string(data)
	if kind == "Script" && !scriptName(path) && !strings.HasPrefix(strings.TrimPrefix(text, "\ufeff"), "#!") && !executable {
		s.issue(path, "unclear", ref)
		return
	}
	s.size += len(data) + len(path)
	if s.size > scanLimit {
		s.err = errors.New("Scan exceeds the 8 MiB output limit. No file was written.")
		return
	}
	id := fmt.Sprintf("f%d", len(s.report.Files)+1)
	title := filepath.Base(path)
	if strings.TrimSpace(title) == "" {
		title = "Untitled " + kind
	}
	if !utf8.ValidString(path) || len(path) > 4096 || utf8.RuneCountInString(title) > 255 {
		s.err = errors.New("A source path cannot be represented in the scan format. No file was written.")
		return
	}
	s.report.Files = append(s.report.Files, scanFile{id, path, text, owner, mode, pkg})
	s.report.Suggestions = append(s.report.Suggestions, suggestion{title, kind, []string{id}})
	if kind != "Script" {
		s.references(path, id, text)
	}
}
