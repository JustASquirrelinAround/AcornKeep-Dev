package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSystemBackfillAndEdits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = old.Exec(strings.Join(migrations[:3], "") + "PRAGMA user_version=3;"); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"home  NAS", " Home Nas ", " "} {
		body, _ := json.Marshal(Entry{Server: name})
		if _, err = old.Exec("INSERT INTO entries(body,modified,archived,searchable) VALUES(?,1,?,'')", string(body), i == 1); err != nil {
			t.Fatal(err)
		}
	}
	old.Close()
	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if snapshots, _ := filepath.Glob(path + ".v3.*.bak"); len(snapshots) != 1 {
		t.Fatal(snapshots)
	}
	check := func(want string) {
		t.Helper()
		var got string
		if err := db.QueryRow("SELECT group_concat(entry_id||':'||name,',' ORDER BY entry_id) FROM entry_systems JOIN systems ON system_id=id").Scan(&got); err != nil || got != want {
			t.Fatal(got, err)
		}
	}
	check("1:Home Nas,2:Home Nas")
	e, err := get(db, 1)
	if err != nil || e.Server != "home  NAS" {
		t.Fatal(e, err)
	}
	e.Server = "Studio"
	if _, err = save(db, e); err != nil {
		t.Fatal(err)
	}
	check("1:Studio,2:Home Nas")
	e.Version++
	e.Server = ""
	if _, err = save(db, e); err != nil {
		t.Fatal(err)
	}
	check("2:Home Nas")
}

func TestReviewTransaction(t *testing.T) {
	a := &app{db: database(t)}
	if err := a.password(random(), true); err != nil {
		t.Fatal(err)
	}
	owner, other := random(), random()
	for _, key := range []string{owner, other} {
		if _, err := a.db.Exec("INSERT INTO sessions VALUES(?,1,unixepoch()+600)", digest(key)); err != nil {
			t.Fatal(err)
		}
	}
	post := func(path, key, body string, want int) string {
		t.Helper()
		r := httptest.NewRequest("POST", "http://localhost/scan/"+path, strings.NewReader(body))
		r.AddCookie(&http.Cookie{Name: "session", Value: key})
		if path == "import" {
			r.Header.Set("Content-Type", "application/json")
			if key != "" {
				r.Header.Set("X-CSRF-Token", digest("csrf"+key))
			}
		} else {
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s: got %d want %d", path, w.Code, want)
		}
		return w.Body.String()
	}
	csrf := "csrf=" + digest("csrf"+owner)
	start := func() string {
		var response struct{ Ticket string }
		if err := json.Unmarshal([]byte(post("review", owner, csrf, 200)), &response); err != nil || response.Ticket == "" {
			t.Fatal(err)
		}
		return response.Ticket
	}
	raw, err := os.ReadFile("docs/import/example.json")
	if err != nil {
		t.Fatal(err)
	}
	s := selection{Name: "Office", Ticket: start()}
	if err = json.Unmarshal(raw, &s.Report); err != nil {
		t.Fatal(err)
	}
	s.Report.Files[0].Contents = "\ufeffline 1  \r\n"
	s.Purposes = make([]string, len(s.Report.Suggestions))
	s.Purposes[0] = "Nightly copy"
	payload := func() string { b, _ := json.Marshal(s); return string(b) }
	post("import", "", payload(), 403)
	post("import", other, payload(), 410)
	post("review", owner, "csrf=wrong", 403)
	post("discard", owner, csrf+"&id="+url.QueryEscape(s.Ticket), 204)
	post("import", owner, payload(), 410)
	s.Ticket = start()
	a.db.Exec("UPDATE reviews SET expires=0")
	post("import", owner, payload(), 410)
	s.Ticket = start()
	post("import", owner, strings.Replace(payload(), "\"timer\"", "\"missing\"", 1), 400)
	post("import", owner, "{\"ID\":2,"+payload()[1:], 400)
	if _, err = a.db.Exec("CREATE TRIGGER fail_second BEFORE INSERT ON entries WHEN (SELECT count(*) FROM entries)>0 BEGIN SELECT RAISE(ABORT,'stop'); END"); err != nil {
		t.Fatal(err)
	}
	post("import", owner, payload(), 500)
	var n int
	if err := a.db.QueryRow("SELECT (SELECT count(*) FROM entries)+(SELECT count(*) FROM systems)").Scan(&n); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	a.db.Exec("DROP TRIGGER fail_second")
	post("import", owner, payload(), 200)
	post("import", owner, payload(), 410)
	e, err := get(a.db, 1)
	if err != nil || e.Purpose != "Nightly copy" || e.Command != "" || e.Server != "Office" || len(e.Files) != 3 || e.Files[0].Contents != s.Report.Files[0].Contents || e.Files[0].Mode != "0644" || e.Files[0].Owner != "root" {
		t.Fatal(err, e)
	}
	a.db.Exec("UPDATE entries SET archived=1 WHERE id=1")
	saved := post("paths", owner, csrf+"&id=1", 200)
	if !strings.Contains(saved, "\"Archived\":true") || !strings.Contains(saved, "photos.timer") || strings.Contains(saved, "line 1") {
		t.Fatal("expected archived paths only")
	}
	s.Ticket = start()
	post("import", owner, payload(), 409)
	s.ID = 1
	s.Name = "Changed"
	post("import", owner, payload(), 409)
	s.Name = "Office"
	post("import", owner, payload(), 200)
	if err := a.db.QueryRow("SELECT count(*) FROM entry_systems WHERE system_id=1").Scan(&n); err != nil || n != 10 {
		t.Fatal(n, err)
	}
}

func TestReviewCopies(t *testing.T) {
	r := scanReport{Format: "acornkeep.scan", Version: 1, Machine: scanMachine{Hostname: "machine", Platform: "Linux"}, Files: []scanFile{{ID: "a", Path: "crontab:alex", Contents: strings.Repeat("x", 1<<20)}}}
	s := selection{Name: "machine", Report: r}
	for range 8 {
		s.Report.Suggestions = append(s.Report.Suggestions, suggestion{Title: "job", Type: "Scheduled job", Files: []string{"a"}})
		s.Purposes = append(s.Purposes, "")
	}
	if _, err := s.entries(); err == nil {
		t.Fatal("accepted oversized expanded entries")
	}
	s.Report.Suggestions = s.Report.Suggestions[:2]
	s.Purposes = s.Purposes[:2]
	entries, err := s.entries()
	if err != nil {
		t.Fatal(err)
	}
	entries[0].Files[0].Contents = ""
	f := entries[1].Files[0]
	if f.Name != "crontab" || f.Note != "crontab:alex" || f.Path != "" || len(f.Contents) != 1<<20 {
		t.Fatal("incorrect crontab copy")
	}
}
