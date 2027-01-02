package main

import (
	"embed"
	"encoding/json"
	strict "encoding/json/v2"
	"io"
	"net/http"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

//go:embed scripts/*
var sources embed.FS

func (p Page) Script(name string) string {
	data, _ := sources.ReadFile("scripts/" + name)
	return string(data)
}

// A key can deposit one report. Only the browser session that created it
// can retrieve it. Nothing goes into the notebook automatically.
type pendingScan struct {
	owner   string
	scheme  string
	expires time.Time
	data    []byte
	busy    bool
}
type scanInbox struct {
	sync.Mutex
	jobs map[string]*pendingScan
}

func (s *scanInbox) logout(owner string) {
	s.Lock()
	defer s.Unlock()
	for id, j := range s.jobs {
		if j.owner == owner {
			delete(s.jobs, id)
		}
	}
}

// Use the socket peer, never a client-supplied forwarding header.
// A configured TLS terminator must block direct access to its backend.
func scanScheme(r *http.Request) string {
	if r.TLS != nil || os.Getenv("ACORNKEEP_HTTPS") == "1" {
		return "https"
	}
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	if err == nil {
		ip := peer.Addr().Unmap()
		if ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
			return "http"
		}
	}
	return ""
}

func (a *app) scanAction(w http.ResponseWriter, r *http.Request, owner string) {
	scheme := scanScheme(r)
	if scheme == "" || (r.URL.Path == "/scan/start" && scheme == "http" && r.PostForm.Get("allowHTTP") != "yes") {
		http.Error(w, "Confirm HTTP on a trusted local network or use HTTPS.", 403)
		return
	}
	s := &a.scans
	s.Lock()
	defer s.Unlock()
	if r.URL.Path == "/scan/start" {
		if len(s.jobs) >= 6 {
			http.Error(w, "Close an active scan or wait for a link to expire.", 429)
			return
		}
		if s.jobs == nil {
			s.jobs = make(map[string]*pendingScan)
		}
		key := random()
		id := digest(key)
		const lifetime = 30 * time.Minute
		s.jobs[id] = &pendingScan{owner: owner, scheme: scheme, expires: time.Now().Add(lifetime)}
		time.AfterFunc(lifetime, func() { s.Lock(); delete(s.jobs, id); s.Unlock() })
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"id": id, "key": key})
		return
	}
	id := r.PostForm.Get("id")
	j := s.jobs[id]
	if j == nil || j.owner != owner || j.scheme != scheme || !time.Now().Before(j.expires) {
		http.Error(w, "Scan expired or canceled.", 410)
		return
	}
	if r.URL.Path == "/scan/cancel" {
		delete(s.jobs, id)
		w.WriteHeader(204)
		return
	}
	if j.data == nil {
		w.WriteHeader(204)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(j.data)
}

func validScan(data []byte) bool {
	var report scanReport
	if !utf8.Valid(data) || strict.Unmarshal(data, &report, strict.RejectUnknownMembers(true)) != nil {
		return false
	}
	return validReport(report)
}
func validReport(report scanReport) bool {
	if report.Format != "acornkeep.scan" || report.Version != 1 || !slices.Contains([]string{"Windows", "macOS", "Linux"}, report.Machine.Platform) || strings.TrimSpace(report.Machine.Hostname) == "" || (len(report.Files) == 0 && len(report.Issues) == 0) || len(report.Issues) > 5000 || len(report.Files) > 1000 {
		return false
	}
	if report.ScannedAt != "" {
		d, err := time.Parse("2006-01-02T15:04:05Z", report.ScannedAt)
		if err != nil || d.Format("2006-01-02T15:04:05Z") != report.ScannedAt {
			return false
		}
	}
	seen := map[string]bool{}
	paths := map[string]bool{}
	for _, f := range report.Files {
		if paths[f.Path] || seen[f.ID] || strings.TrimSpace(f.ID) == "" || strings.TrimSpace(f.Path) == "" || len(f.Path) > 4096 || strings.ContainsRune(f.Contents, 0) || len(f.Contents) > 1<<20 {
			return false
		}
		if (f.Mode != "" && (len(f.Mode) != 4 || strings.Trim(f.Mode, "01234567") != "")) || !slices.Contains([]string{"", "unknown", "unowned"}, f.Package) {
			return false
		}
		seen[f.ID] = true
		paths[f.Path] = true
	}
	for _, issue := range report.Issues {
		if strings.TrimSpace(issue.Path) == "" || strings.TrimSpace(issue.Reason) == "" {
			return false
		}
		refs := map[string]bool{}
		for _, id := range issue.Files {
			if !seen[id] || refs[id] {
				return false
			}
			refs[id] = true
		}
	}
	if len(report.Suggestions) == 0 {
		return true
	} // Ungrouped 2B reports.
	if len(report.Suggestions) > 1000 {
		return false
	}
	used := map[string]bool{}
	for _, g := range report.Suggestions {
		if strings.TrimSpace(g.Title) == "" || !slices.Contains(types, g.Type) || len(g.Files) == 0 || len(g.Files) > 100 {
			return false
		}
		members := map[string]bool{}
		for _, id := range g.Files {
			if !seen[id] || members[id] {
				return false
			}
			used[id] = true
			members[id] = true
		}
	}
	return len(used) == len(seen)
}

func (a *app) receiveScan(w http.ResponseWriter, r *http.Request) {
	key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	scheme := scanScheme(r)
	if !ok || len(key) != 48 || scheme == "" {
		http.Error(w, "Use a valid key and the original scan address.", 403)
		return
	}
	s := &a.scans
	id := digest(key)
	s.Lock()
	j := s.jobs[id]
	if j != nil && j.scheme != scheme {
		s.Unlock()
		http.Error(w, "Use the original scan address.", 403)
		return
	}
	if j == nil || j.busy || j.data != nil || !time.Now().Before(j.expires) {
		s.Unlock()
		http.Error(w, "Scan unavailable.", 410)
		return
	}
	j.busy = true
	s.Unlock()
	defer func() { s.Lock(); j.busy = false; s.Unlock() }()
	var active bool
	if err := a.db.QueryRow("SELECT EXISTS(SELECT 1 FROM sessions WHERE token=? AND expires>unixepoch())", j.owner).Scan(&active); err != nil || !active {
		http.Error(w, "Session expired.", 403)
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8<<20))
	if err != nil {
		http.Error(w, "Choose fewer files.", 413)
		return
	}
	if !validScan(data) {
		http.Error(w, "Invalid scan report.", 400)
		return
	}
	s.Lock()
	defer s.Unlock()
	if s.jobs[id] != j || !time.Now().Before(j.expires) {
		http.Error(w, "Scan unavailable.", 410)
		return
	}
	j.data = data
	w.WriteHeader(http.StatusCreated)
}
