package main

import (
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestPhoneUpgrade(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v5.db")
	old, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	const raw = `{"Title":"Job", "Notes":"a\r\nb"}`
	_, err = old.Exec(strings.Join(migrations[:5], "") + `PRAGMA user_version=5;
 INSERT INTO entries(modified,body,searchable) VALUES(1,'` + raw + `','job');`)
	old.Close()
	if err != nil {
		t.Fatal(err)
	}
	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var body string
	var count int
	if err = db.QueryRow("SELECT body,(SELECT count(*) FROM phone_notes) FROM entries").Scan(&body, &count); err != nil || body != raw || count != 0 {
		t.Fatal(body, count, err)
	}
	if snapshots, _ := filepath.Glob(path + ".v5.*.bak"); len(snapshots) != 1 {
		t.Fatal(snapshots)
	}
}

func TestPhoneNotes(t *testing.T) {
	db := database(t)
	a := app{db: db}
	id, err := save(db, Entry{Title: "Job", Notes: "a\r\nb", Command: "hello", Server: "nas"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = save(db, Entry{Title: "Other", Notes: "check"}); err != nil {
		t.Fatal(err)
	}
	action := func(input noteRequest, want int) {
		t.Helper()
		path := "/note"
		if input.Version != 0 {
			path = "/note-done"
		}
		data, _ := json.Marshal(input)
		w := httptest.NewRecorder()
		show := a.noteAction(w, httptest.NewRequest("POST", path, strings.NewReader(string(data))), id)
		if w.Code != want || show != (want == 200) {
			t.Fatalf("%d %s, show=%v", w.Code, w.Body, show)
		}
	}
	check := func(want int) Entry {
		t.Helper()
		e, n, err := entryWithNotes(db, id)
		if err != nil || len(n) != want {
			t.Fatal(n, err)
		}
		p := Page{Browse: Browse{Review: true}}
		if err = p.browse(db); err != nil || p.Waiting != min(want, 1) || p.Total != min(want, 1) {
			t.Fatal(p.Browse, err)
		}
		return e
	}
	stale := check(0)
	action(noteRequest{Text: "  "}, 422)
	n := noteRequest{Key: "first", Text: "check\nlogs"}
	action(n, 200)
	action(n, 200)
	action(noteRequest{Key: "first", Text: "changed"}, 409)
	first := check(1)
	if first.Notes != "a\r\nb\n\ncheck\nlogs" || first.Version != stale.Version+1 {
		t.Fatal(first)
	}
	if _, err = save(db, stale); err == nil {
		t.Fatal("stale edit replaced phone note")
	}
	n.Key = "second"
	action(n, 200)
	action(noteRequest{Version: first.Version}, 409)
	both := check(2)
	if both.Notes != first.Notes+"\n\n"+n.Text || both.Command != "hello" {
		t.Fatal(both)
	}
	both.Notes = "a\r\nb\r\n\r\ncheck\r\nlogs"
	if _, err = save(db, both); err != nil {
		t.Fatal(err)
	}
	remaining := check(1)
	action(noteRequest{Version: remaining.Version}, 204)
	done := check(0)
	if done.Notes != remaining.Notes || done.Version != remaining.Version {
		t.Fatal(done)
	}
	action(noteRequest{Text: "remove me"}, 200)
	edit := check(1)
	edit.Notes = done.Notes
	if _, err = save(db, edit); err != nil {
		t.Fatal(err)
	}
	check(0)
	action(noteRequest{Text: "keep me"}, 200)
	for _, archived := range []bool{true, false} {
		if _, err = db.Exec("UPDATE entries SET archived=? WHERE id=?", archived, id); err != nil {
			t.Fatal(err)
		}
		if archived {
			action(n, 409)
			check(0)
		} else {
			check(1)
		}
	}
	if _, err = db.Exec("DELETE FROM entries WHERE id=?", id); err != nil {
		t.Fatal(err)
	}
	action(n, 404)
	var count int
	if err = db.QueryRow("SELECT count(*) FROM phone_notes").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}
