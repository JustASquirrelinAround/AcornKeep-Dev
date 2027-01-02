package main

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestArtUpgrade(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v4.db")
	old, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	const raw = `{"Title":"Photo job",  "Server":"nas","Notes":"a\r\nb"}`
	if _, err = old.Exec(strings.Join(migrations[:4], "") + `PRAGMA user_version=4;
 INSERT INTO systems(name,normalized) VALUES('nas','nas');
 INSERT INTO entries(modified,body,searchable) VALUES(1,'` + raw + `','nas');
 INSERT INTO entry_systems VALUES(1,1);`); err != nil {
		t.Fatal(err)
	}
	old.Close()
	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var body, drawing, color string
	err = db.QueryRow("SELECT body,drawing,color FROM entries,systems").Scan(&body, &drawing, &color)
	if err != nil || raw != body || drawing != "" || color != "" {
		t.Fatal(body, drawing, color, err)
	}
	if snapshots, _ := filepath.Glob(path + ".v4.*.bak"); len(snapshots) != 1 {
		t.Fatal(snapshots)
	}
}
func TestArtwork(t *testing.T) {
	for name, want := range map[string]string{"nas": "nas", "garage-pi2": "board", "pi-hole": "router", "media-server": "tv", "vps1": "cloud", "office-pc": "tower", "MacBook Air": "laptop", "bob": "mini"} {
		if got := (SystemArt{Name: name}).Guess(); got != want {
			t.Error(name, got)
		}
	}
	s := SystemArt{Name: "bob", Platform: "Windows"}
	if s.Shape().ID != "tower" {
		t.Fatal(s)
	}
	s.Drawing = "hub"
	if s.Shape().ID != "hub" {
		t.Fatal(s)
	}
	for _, c := range []struct {
		e    Entry
		want string
	}{
		{Entry{Type: "Scheduled job"}, "clock"}, {Entry{Command: "df -h"}, "space"}, {Entry{Files: []File{{}}}, "folder"}, {Entry{}, "note"}, {Entry{Command: "df", Picture: "key"}, "key"},
	} {
		if c.e.Icon() != c.want {
			t.Error(c)
		}
	}
	db := database(t)
	e := Entry{Server: "nas", Type: "General", Title: "Demo", Command: "df", Picture: "shield", newStyle: Style{"rack", "orange"}}
	id, err := save(db, e)
	if err != nil {
		t.Fatal(err)
	}
	got, err := get(db, id)
	if err != nil || got.Picture != "shield" || strings.Contains(got.searchText(), "shield") {
		t.Fatal(got, err)
	}
	e.Server = " NAS "
	e.newStyle = Style{"mini", "cream"}
	if _, err = save(db, e); err != nil {
		t.Fatal(err)
	}
	machines, err := systemArt(db, "")
	if err != nil || len(machines) != 1 || machines[0].Drawing != "rack" || machines[0].Color != "orange" {
		t.Fatal(machines, err)
	}
}
func TestShelfPages(t *testing.T) {
	db := database(t)
	for n := 0; n <= 20; n++ {
		if n > 0 {
			if _, err := save(db, Entry{Server: fmt.Sprintf("nas-%d", n), Type: "General", Title: "Example", Command: "date"}); err != nil {
				t.Fatal(err)
			}
		}
		for _, q := range []string{"", "example"} {
			p := Page{Q: q}
			if err := p.browse(db); err != nil {
				t.Fatal(err)
			}
			if len(p.Shelf) != n || p.Total != n {
				t.Fatal(n, p.Total)
			}
			if q == "" && n > 0 {
				if p.Next != "" || p.Previous != "" || len(p.Groups) != 1 || p.Groups[0].Name != fmt.Sprintf("nas-%d", n) || p.Page != (n-1)/8 {
					t.Fatal(n, p.Browse)
				}
			} else if len(p.Groups) != min(n, 8) || (p.Next != "") != (n > 8) {
				t.Fatal(n, p.Browse)
			}
		}
	}
}

func TestNotebookSummary(t *testing.T) {
	e := Entry{Title: "Copy files", Purpose: "Copy files", CommandDescription: "Copy the shared folder", Notes: "Check the disk first", Command: "rsync -a src/ dst/", Files: []File{{Name: "copy.ini", Contents: "private content"}}}
	check := func(want string) {
		t.Helper()
		r := result(1, e, "")
		if r.Summary != want || r.FileCount != len(e.Files) || r.Command != e.Command {
			t.Fatalf("summary %q, expected %q, files %d", r.Summary, want, r.FileCount)
		}
	}
	check("Copy the shared folder")
	e.Purpose = "Keep a spare copy"
	check(e.Purpose)
	e.Purpose, e.CommandDescription = "", ""
	check(e.Notes)
	e.Notes = ""
	check("copy.ini")
	e.Files = nil
	check(e.Command)
	e.Command = strings.Repeat("界", 200)
	check(strings.Repeat("界", 115) + "…")
}
