package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func fixture(t *testing.T, files map[string]string) *linuxScanner {
	t.Helper()
	root := t.TempDir()
	for path, content := range files {
		dest := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dest, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dest, 0640); err != nil {
			t.Fatal(err)
		}
	}
	return newScanner(root, "lab-01", func(path string) string {
		if strings.HasSuffix(path, "/vendor") {
			return "packaged"
		}
		if path == "/usr/local/sbin/tool" {
			return "unknown"
		}
		return "unowned"
	})
}

func TestScanLinuxSources(t *testing.T) {
	const script = "\ufeff#!/bin/sh\r\n  echo 'example'  \r\n"
	files := map[string]string{
		"/etc/passwd": fmt.Sprintf("alex:x:%d:100::/home/alex:/bin/sh\n", os.Getuid()),
		"/home/alex/.config/systemd/user/local.service":      "[Service]\nExecStart=/opt/tools/user.py",
		"/opt/tools/user.py":                                 "print('fixture')",
		"/etc/systemd/system/photos.timer":                   "[Timer]\nOnCalendar=daily",
		"/etc/systemd/system/photos.service":                 "[Service]\nExecStart=/bin/sh \"/opt/photos archive.sh\" --quiet\nExecStartPost=/opt/check.sh",
		"/etc/systemd/system/photos.service.d/override.conf": "ExecStart=\nExecStart=/opt/check.sh",
		"/opt/photos archive.sh":                             script,
		"/opt/check.sh":                                      "#!/bin/sh\nexit 9",
		"/etc/crontab":                                       "SHELL=/bin/sh\n@daily root /opt/reports.sh",
		"/opt/reports.sh":                                    "echo report",
		"/etc/cron.d/test":                                   "5 4 * * 1 root /usr/bin/python3 /opt/weekly.py",
		"/opt/weekly.py":                                     "print(1)",
		"/var/spool/cron/crontabs/alex":                      "0 1 * * * /opt/mine.sh",
		"/opt/mine.sh":                                       "echo user",
		"/var/spool/cron/sam":                                "@reboot /opt/boot.sh",
		"/opt/boot.sh":                                       "echo boot",
		"/usr/local/bin/special [name].sh":                   script,
		"/usr/local/sbin/tool":                               "#!/bin/sh\nexit 1",
		"/etc/cron.daily/vendor":                             "packaged text",
		"/etc/systemd/system/ignored.target":                 "ignore",
	}
	for _, period := range []string{"hourly", "daily", "weekly", "monthly"} {
		files["/etc/cron."+period+"/backup"] = "#!/bin/sh\nexit 2"
	}
	s := fixture(t, files)
	s.collect()
	data, err := s.encode()
	if err != nil {
		t.Fatal(err)
	}
	var r scanReport
	if err = json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	if r.Version != 1 || r.Format != "acornkeep.scan" || r.Machine.Platform != "Linux" || r.Machine.Hostname != "lab-01" {
		t.Fatal("invalid header")
	}
	if len(r.Issues) != 1 || r.Issues[0].Reason != "packaged" || bytes.Contains(data, []byte("packaged text")) {
		t.Fatal(r.Issues)
	}
	delete(files, "/etc/passwd")
	delete(files, "/etc/cron.daily/vendor")
	delete(files, "/etc/systemd/system/ignored.target")
	if len(r.Suggestions) != len(r.Files)-9 {
		t.Fatal(r.Suggestions)
	}
	if r.Suggestions[0].Type != "Scheduled job" || len(r.Suggestions[0].Files) != 5 {
		t.Fatal(r.Suggestions[0])
	}
	for _, f := range r.Files {
		original, ok := files[f.Path]
		if !ok || f.Contents != original || f.Owner != "alex" || f.Mode != "0640" {
			t.Errorf("wrong metadata or text for %s", f.Path)
		}
		if f.Path == "/usr/local/sbin/tool" && f.Package != "unknown" {
			t.Error("lost package uncertainty")
		}
		delete(files, f.Path)
	}
	for p := range files {
		t.Errorf("missing %s", p)
	}
}

func TestScanRejectsUnsafeSources(t *testing.T) {
	s := fixture(t, map[string]string{
		"/etc/cron.d/jobs":                 "* * * * * root /opt/missing.sh\n@daily root /opt/link/run.sh\n@daily root /opt/link/run.sh\n@daily root /bin/sh -c 'echo x'\n@daily root /mnt/share/run.sh",
		"/etc/systemd/system/test.service": "ExecStart=/opt/missing.sh",
		"/usr/local/bin/blob":              "abc\x00xyz",
		"/usr/local/bin/bad.sh":            "\xff",
		"/usr/local/bin/large.sh":          strings.Repeat("x", fileLimit+1),
		"/usr/local/bin/boundary.sh":       strings.Repeat("x", fileLimit),
		"/opt/other/run.sh":                "echo must-not-appear",
		"/mnt/share/run.sh":                "echo must-not-appear",
		"/proc/self/mountinfo":             "7 1 8:9 / /mnt/share rw - nfs test rw\n",
	})
	for dest, link := range map[string]string{"other": "/opt/link", "/dev/null": "/usr/local/bin/link"} {
		if err := os.Symlink(dest, filepath.Join(s.root, link)); err != nil {
			t.Fatal(err)
		}
	}
	if err := unix.Mkfifo(filepath.Join(s.root, "usr/local/bin/pipe"), 0600); err != nil {
		t.Fatal(err)
	}
	s.collect()
	data, err := s.encode()
	if err != nil || bytes.Contains(data, []byte("must-not-appear")) {
		t.Fatal("invalid scan", err)
	}
	want := map[string]string{"blob": "binary", "bad.sh": "binary", "large.sh": "too_large", "jobs": "unclear", "link": "link", "pipe": "binary", "missing.sh": "unreadable", "/opt/link/run.sh": "link", "/mnt/share/run.sh": "unreadable"}
	for _, issue := range s.report.Issues {
		key := filepath.Base(issue.Path)
		if key == "run.sh" {
			key = issue.Path
		}
		if want[key] != issue.Reason {
			t.Errorf("unexpected issue %+v", issue)
		}
		if key == "missing.sh" && len(issue.Files) != 2 || key == "/opt/link/run.sh" && len(issue.Files) != 1 {
			t.Error(issue)
		}
		delete(want, key)
	}
	if len(want) > 0 || len(s.report.Files) != 3 {
		t.Fatal(want, len(s.report.Files))
	}
}

func TestScanLiteralCommands(t *testing.T) {
	for _, cmd := range []string{"sh -c 'echo test'", "./script", "$HOME/foo", "/tmp/../etc/test", "/a | /b", "/usr/bin/python3 -m job", "/usr/bin/env bash ./job", "/bin/sh /tmp/*.sh", "/tmp/a$(echo test)", "/a; /b"} {
		if scriptPath(cmd) != "" {
			t.Errorf("ambiguous command accepted: %q", cmd)
		}
	}
}

func TestScanLimitsAndPrivateOutput(t *testing.T) {
	s := fixture(t, nil)
	s.collect()
	b, err := s.encode()
	if err != nil || !bytes.Contains(b, []byte(`"files":[],"suggestions":[],"issues":[]`)) {
		t.Fatal("empty scan", err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "result.json")
	if err = writeScan(path, b); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil || st.Mode().Perm() != 0600 {
		t.Fatal("output is not private")
	}
	link := filepath.Join(dir, "link")
	if err = os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{path, link} {
		if writeScan(p, nil) == nil {
			t.Fatal("overwrote output")
		}
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, b) {
		t.Fatal("existing file changed")
	}
	s.report.Files = append(s.report.Files, scanFile{Contents: strings.Repeat("<", scanLimit/6+1)})
	if _, err = s.encode(); err == nil {
		t.Fatal("escaped JSON exceeds limit")
	}
	s.report.Files = make([]scanFile, maxSuggestions)
	s.capture("/opt/overflow.sh", "Script", "", false)
	if s.report.Issues[0].Reason != "limit" {
		t.Fatal("missing limit warning")
	}
	for _, args := range [][]string{nil, {"--output", ""}, {"--output", "foo", "unexpected"}, {"--invalid"}} {
		if err = runScan(args, &bytes.Buffer{}); err == nil {
			t.Fatal("invalid arguments accepted")
		}
	}
}

func TestSchedulerCrontab(t *testing.T) {
	s := fixture(t, map[string]string{"/opt/local.sh": "#!/bin/sh\n"})
	s.addFile("crontab:alex", "Scheduled job", "", "unowned", "alex", "", []byte("@daily /opt/local.sh\n"), false)
	if len(s.report.Files) != 2 || s.report.Files[1].Path != "/opt/local.sh" || s.report.Files[0].Mode != "" {
		t.Fatal(s.report)
	}
}

func TestRelatedFiles(t *testing.T) {
	const root = "/etc/systemd/system/"
	s := fixture(t, map[string]string{
		root + "daily.timer":                  "[Unit]\nDescription=Daily report\n[Timer]\nUnit=run.service",
		root + "daily.service":                "[Service]\nExecStart=/opt/daily.sh",
		root + "weekly.timer":                 "[Timer]\nUnit=daily.service",
		root + "weekly.timer.d/override.conf": "[Timer]\nUnit=run.service",
		root + "run.service":                  "ExecStart=/opt/shared.sh\nExecStartPost=/opt/shared.sh",
		root + "run.service.d/custom.conf":    "ExecStop=/opt/stop.sh",
		"/opt/shared.sh":                      "# shared", "/opt/stop.sh": "# stop", "/opt/daily.sh": "# daily",
		"/etc/cron.d/report":    "@weekly root /opt/shared.sh\n@daily root /opt/shared.sh",
		"/usr/local/bin/run.sh": "# unrelated", root + "missing.timer": "Unit=missing.service",
	})
	s.collect()
	paths := map[string]string{}
	for _, f := range s.report.Files {
		paths[f.ID] = f.Path
	}
	got := map[string][]string{}
	for _, g := range s.report.Suggestions {
		if _, exists := got[g.Title]; exists {
			t.Fatal("duplicate", g)
		}
		for _, id := range g.Files {
			got[g.Title] = append(got[g.Title], paths[id])
		}
	}
	want := map[string][]string{
		"Daily report":  {root + "daily.timer", root + "run.service", root + "run.service.d/custom.conf", "/opt/shared.sh", "/opt/stop.sh"},
		"weekly.timer":  {root + "weekly.timer", root + "weekly.timer.d/override.conf", root + "run.service", root + "run.service.d/custom.conf", "/opt/shared.sh", "/opt/stop.sh"},
		"daily.service": {root + "daily.service", "/opt/daily.sh"},
		"report":        {"/etc/cron.d/report", "/opt/shared.sh"},
		"run.sh":        {"/usr/local/bin/run.sh"},
		"missing.timer": {root + "missing.timer"},
	}
	if len(want) != len(got) {
		t.Fatal(got)
	}
	for title, files := range want {
		if !slices.Equal(got[title], files) {
			t.Errorf("%s: %v", title, got[title])
		}
	}
}
