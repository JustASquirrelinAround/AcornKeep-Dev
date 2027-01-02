package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func database(t testing.TB) *sql.DB {
	t.Helper()
	db, err := openDB(filepath.Join(t.TempDir(), "ak.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestStorage(t *testing.T) {
	db := database(t)
	var fk int
	if err := db.QueryRow("PRAGMA foreign_keys").Scan(&fk); err != nil || fk != 1 {
		t.Fatal("foreign keys disabled", err)
	}
	e := Entry{Title: " Home ", Notes: " mount -a  \r\n", Purpose: "pihole-FTL", Type: "General", Files: []File{{Name: "Backup.ps1", Path: `C:\Scripts\Backup.ps1`, Contents: "\ufeff%APPDATA%\r\n\t"}}}
	e.Steps[2] = []Step{{"remove service", "/etc/systemd/system"}}
	id, err := save(db, e)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"home", "mount -a", "%APPDATA%", `C:\Scripts\Backup.ps1`, "pihole-FTL", "/etc/systemd/system", "remove service"} {
		r, _, err := search(db, q, false, 0)
		if err != nil || len(r) != 1 || !strings.Contains(strings.ToLower(r[0].Excerpt), strings.ToLower(q)) {
			t.Errorf("search %q: %v %v", q, r, err)
		}
	}
	r, _, _ := search(db, "%APP%", false, 0)
	if len(r) != 0 {
		t.Fatal("wildcard matched")
	}
	got, err := get(db, id)
	if err != nil || got.Notes != e.Notes || got.Files[0] != e.Files[0] {
		t.Fatal("text changed", err)
	}
	got.Title = "Updated"
	if _, err = save(db, got); err != nil {
		t.Fatal(err)
	}
	got.Title = "Stale"
	if _, err = save(db, got); !errors.Is(err, conflict) {
		t.Fatal(err)
	}
	for range initialRows + 1 {
		if _, err = save(db, e); err != nil {
			t.Fatal(err)
		}
	}
	r, more, err := search(db, "", false, 0)
	if err != nil || !more || len(r) != initialRows {
		t.Fatal("first page", err)
	}
	p := Page{Browse: Browse{Open: map[string]int{digest("")[:16]: 28}}}
	if err = p.browse(db); err != nil || len(p.Groups) != 1 || p.Groups[0].Name != "No machine set" || len(p.Groups[0].Results) != initialRows+2 || p.Groups[0].Results[initialRows+1].Title != "Updated" {
		t.Fatal("expand", err)
	}

}

func TestMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("CREATE TABLE previous(value); INSERT INTO previous VALUES(42);"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	backups, _ := filepath.Glob(path + ".v0.*.bak")
	if len(backups) != 1 {
		t.Fatal("missing migration backup")
	}
	old, err := sql.Open("sqlite3", backups[0])
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	var n int
	if err = old.QueryRow("SELECT value FROM previous").Scan(&n); err != nil || n != 42 {
		t.Fatal("invalid backup", err)
	}
	if _, err = db.Exec("PRAGMA user_version=99"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if _, err = openDB(path); err == nil {
		t.Fatal("accepted future schema")
	}
}

func TestValidation(t *testing.T) {
	for _, e := range []Entry{{Title: " ", Type: "General", Notes: "abc"}, {Title: "x", Type: "General"}, {Title: "x", Type: "General", Files: []File{{Name: "a", Contents: "\x00"}}}, {Title: "x", Type: "General", Files: []File{{Name: "a", Contents: strings.Repeat("x", 1<<20+1)}}}} {
		if e.validate() == "" {
			t.Fatal("invalid entry accepted")
		}
	}
}

func BenchmarkSearch(b *testing.B) {
	db := database(b)
	f := File{Name: "job.sh", Path: "/usr/local/bin/job.sh", Contents: strings.Repeat("echo example\n", 80)}
	for i := range 1000 {
		e := Entry{Server: fmt.Sprintf("host-%d", i%30), Title: fmt.Sprintf("Job %d", i), Type: "Script", Files: []File{f, f, f}}
		e.Files[2].Contents += fmt.Sprintf("job-%04d", i)
		if _, err := save(db, e); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	for b.Loop() {
		p := Page{Q: "job-0001"}
		if err := p.browse(db); err != nil || len(p.Groups) != 1 || len(p.Groups[0].Results) != 1 {
			b.Fatal(err)
		}
	}
}

func TestRankedSearch(t *testing.T) {
	db := database(t)
	cmd := "tar -czf /mnt/nas/photos.tgz \\\n  /home/sam/photos"
	first, err := save(db, Entry{Title: "Backup photos", Type: "General", Notes: cmd})
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"backup photos", "photos backup", "Backup photos ", "backup   photos", strings.ReplaceAll(cmd, "\n", " ")} {
		r, _, err := search(db, q, false, 0)
		if err != nil || len(r) != 1 || r[0].Excerpt == "" {
			t.Fatalf("%q: %v %v", q, r, err)
		}
	}
	for range initialRows + 2 {
		if _, err = save(db, Entry{Title: "photos before backup", Type: "General"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = db.Exec("UPDATE entries SET modified=1"); err != nil {
		t.Fatal(err)
	}
	p := Page{Q: "backup photos", Browse: Browse{Open: map[string]int{digest("")[:16]: 25}}}
	if err = p.browse(db); err != nil || len(p.Groups) != 1 {
		t.Fatal(err)
	}
	r := p.Groups[0].Results
	if len(r) != initialRows+3 || r[0].ID != first {
		t.Fatal("phrase order", r)
	}
	seen := map[int64]bool{}
	for _, hit := range r {
		if seen[hit.ID] || !strings.Contains(strings.ToLower(hit.Title), "backup") {
			t.Fatal(hit)
		}
		seen[hit.ID] = true
	}

}

func TestUpgradeNotesAndCommand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = old.Exec(migrations[0] + "PRAGMA user_version=1;"); err != nil {
		t.Fatal(err)
	}
	notes := "  legacy\r\n   notes  \n"
	raw, _ := json.Marshal(map[string]string{"Title": "Upgrade", "Type": "General", "Notes": notes})
	if _, err = old.Exec("INSERT INTO entries(body,modified,searchable) VALUES(?,1,'old')", string(raw)); err != nil {
		t.Fatal(err)
	}
	old.Close()
	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	e, err := get(db, 1)
	if err != nil || e.Command != "" || e.Notes != notes {
		t.Fatal("migration changed notes", err)
	}
	snapshots, _ := filepath.Glob(path + ".v1.*.bak")
	var v int
	if err = db.QueryRow("PRAGMA user_version").Scan(&v); err != nil || v != len(migrations) || len(snapshots) != 1 {
		t.Fatal("upgrade safeguard", err)
	}
	if r, _, err := search(db, "legacy notes", false, 0); err != nil || len(r) != 1 {
		t.Fatal("old index", err)
	}
	e.Notes = ""
	e.Command = " echo test\r\n  "
	if e.validate() != "" {
		t.Fatal("command alone rejected")
	}
	if _, err = save(db, e); err != nil {
		t.Fatal(err)
	}
	if _, err = save(db, e); !errors.Is(err, conflict) {
		t.Fatal("stale command")
	}
	got, err := get(db, 1)
	if err != nil || got.Command != e.Command {
		t.Fatal("changed command", err)
	}
	if r, _, err := search(db, "echo", false, 0); err != nil || len(r) != 1 {
		t.Fatal("missing command", err)
	}
}

func TestDeletedText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "live.db")
	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxIdleConns(0) // Exercise the pragma on each new connection.
	contains := func(marker string) bool {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return bytes.Contains(data, []byte(marker))
	}
	before, after := random(), random()
	id, err := save(db, Entry{Title: "Test", Notes: strings.Repeat(before, 200)})
	if err != nil || !contains(before) {
		t.Fatal("setup", err)
	}
	e, err := get(db, id)
	if err != nil {
		t.Fatal(err)
	}
	e.Notes = after
	if _, err = save(db, e); err != nil || contains(before) || !contains(after) {
		t.Fatal("edit residue", err)
	}
	if _, err = db.Exec("UPDATE entries SET archived=1 WHERE id=?", id); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("DELETE FROM entries WHERE archived=1 AND id=?", id); err != nil || contains(after) {
		t.Fatal("delete residue", err)
	}
}

func TestItemErrors(t *testing.T) {
	e := Entry{Title: "Title", Type: "General", Files: []File{{Name: "ok"}, {}}}
	if !strings.Contains(e.validate(), "file 2") {
		t.Fatal(e.validate())
	}
	e.Files = nil
	e.Steps[1] = []Step{{Text: "test"}, {}}
	if !strings.Contains(e.validate(), "Check it works: fill in or remove step 2") {
		t.Fatal(e.validate())
	}
}

func TestServerUpgrade(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prior.db")
	old, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	raw := "{\"Title\":\"old\", \"Notes\":\"hello\"}"
	if _, err = old.Exec(migrations[0] + migrations[1] + "PRAGMA user_version=2;"); err != nil {
		t.Fatal(err)
	}
	if _, err = old.Exec("INSERT INTO entries(body,modified,searchable) VALUES(?,1,'old')", raw); err != nil {
		t.Fatal(err)
	}
	old.Close()
	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	files, _ := filepath.Glob(path + ".v2.*.bak")
	var body string
	if err = db.QueryRow("select body from entries").Scan(&body); err != nil || body != raw || len(files) != 1 {
		t.Fatal(body, err, files)
	}
	for i, s := range []string{"x", "a", "b", "c", "d", "a", "  ", " nas ", "archive"} {
		e := Entry{Title: "Test", Type: "General", Server: s}
		if e.validate() == "" {
			t.Fatal("server counted as content")
		}
		e.Command = "true"
		id, err := save(db, e)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec("update entries set archived=?,modified=? where id=?", s == "archive", i, id); err != nil {
			t.Fatal(err)
		}
	}
	names, err := recentServers(db)
	if err != nil || strings.Join(names, ",") != " nas ,a,d,c,b" {
		t.Fatal(err, names)
	}
	if hits, _, err := search(db, "nas", false, 0); err != nil || len(hits) != 1 || hits[0].Excerpt != "nas" {
		t.Fatal(hits, err)
	}
}

func search(db *sql.DB, q string, archive bool, page int) ([]Result, bool, error) {
	p := Page{Q: q, Archive: archive, Browse: Browse{Page: page}}
	err := p.browse(db)
	var rows []Result
	more := p.Next != ""
	for _, m := range p.Groups {
		rows = append(rows, m.Results...)
		more = more || m.Label != ""
	}
	return rows, more, err
}

func TestMachinePages(t *testing.T) {
	db := database(t)
	add := func(name, title string) int64 {
		id, err := save(db, Entry{Title: title, Server: name, Command: "echo", Type: "General"})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	for i := range 60 {
		add("  big  NAS ", fmt.Sprint(i))
	}
	add("Big nas", "latest")
	for i := range 9 {
		add("web-2", fmt.Sprint(i))
	}
	for _, n := range []string{"web-10", "web-12", "web-13", "web-14", "x", "y", "z", ""} {
		add(n, "test")
	}
	p := Page{Browse: Browse{Selected: "all"}}
	if err := p.browse(db); err != nil {
		t.Fatal(err)
	}
	if len(p.Groups) != 8 || p.Groups[0].Name != "Big nas" || p.Groups[0].Results[0].Title != "latest" || p.Groups[0].Label != "Show 20 more of 53" || p.Groups[1].Name != "web-2" || len(p.Groups[1].Results) != 9 || p.Groups[1].Label != "" || p.Groups[2].Name != "web-10" || p.NextNames != "z, No machine set" {
		t.Fatal(p.Browse)
	}
	for _, n := range []int{28, 48, 68} {
		p.Open = expanded([]string{fmt.Sprintf("%s.%d", p.Groups[0].Key, n)})
		if err := p.browse(db); err != nil || len(p.Groups[0].Results) != min(n, 61) {
			t.Fatal(n, err)
		}
	}
	if p.Groups[0].Label != "Show fewer" {
		t.Fatal(p.Groups[0].Label)
	}
	p = Page{Browse: Browse{Page: 999, Selected: "all"}}
	if err := p.browse(db); err != nil || p.Page != 1 || len(p.Groups) != 2 || p.Groups[1].Name != "No machine set" || p.Next != "" {
		t.Fatal(err, p.Browse)
	}
	if len(expanded([]string{"../x", "0123456789abcdef.-3", "0123456789abcdef.26", "0123456789abcdef.99999999999999999", "bad.25"})) != 0 {
		t.Fatal("invalid expansion")
	}
	add("z", "match phrase")
	add("a", "match other phrase")
	id := add("", "match phrase")
	p = Page{Q: "match phrase"}
	if err := p.browse(db); err != nil || machineNames(p.Groups) != "z, No machine set, a" {
		t.Fatal(err, machineNames(p.Groups))
	}
	if _, err := db.Exec("UPDATE entries SET archived=1 WHERE id=?", id); err != nil {
		t.Fatal(err)
	}
	p = Page{Archive: true}
	if err := p.browse(db); err != nil || len(p.Groups) != 1 || p.Groups[0].Results[0].ID != id {
		t.Fatal(err)
	}
}

func TestMachinePreview(t *testing.T) {
	file := File{Name: "photos.timer", Contents: "[Timer]\nOnCalendar=daily\nPersistent=true"}
	e := Entry{Title: "Photo backup", Command: "systemctl list-timers", Purpose: "purpose", Notes: "notes", Files: []File{file}}
	for _, want := range []string{e.Command, e.Notes, e.Purpose, file.Name} {
		if r := result(1, e, "oncalendar"); r.Preview != want || r.Found != "Found in photos.timer: OnCalendar=daily" {
			t.Fatal(r)
		}
		switch want {
		case e.Command:
			e.Command = ""
		case e.Notes:
			e.Notes = ""
		case e.Purpose:
			e.Purpose = ""
		}
	}
}
