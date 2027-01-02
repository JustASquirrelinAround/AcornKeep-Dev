package main

import (
	"database/sql"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"strings"
)

type destination struct {
	ID             int64
	Name, Hostname string
}

type savedPath struct {
	ID          int64
	Title, Path string
	Archived    bool
}

// A review stores only a single-use ticket on the notebook's SQLite connection.
// Closing the connection invalidates every ticket. File previews stay in the tab.
func (a *app) reviewAction(w http.ResponseWriter, r *http.Request, owner string) {
	if r.URL.Path == "/scan/import" {
		a.importReview(w, r, owner)
		return
	}
	tx, err := a.db.Begin()
	if err != nil {
		failure(w)
		return
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`CREATE TEMP TABLE IF NOT EXISTS reviews(ticket TEXT PRIMARY KEY,owner TEXT,expires INTEGER);
 DELETE FROM reviews WHERE expires<=unixepoch() OR owner NOT IN (SELECT token FROM sessions);`); err != nil {
		failure(w)
		return
	}
	var data any
	switch r.URL.Path {
	case "/scan/discard":
		_, err = tx.Exec("DELETE FROM reviews WHERE ticket=? AND owner=?", r.PostForm.Get("id"), owner)
	case "/scan/paths":
		data, err = pathsFor(tx, r.PostForm.Get("id"))
	default:
		var machines []destination
		machines, err = destinations(tx)
		ticket := random()
		if err == nil {
			_, err = tx.Exec("INSERT INTO reviews VALUES(?,?,unixepoch()+86400)", ticket, owner)
		}
		data = struct {
			Ticket   string
			Machines []destination
		}{ticket, machines}
	}
	if err != nil || tx.Commit() != nil {
		failure(w)
		return
	}
	if data == nil {
		w.WriteHeader(204)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.MarshalWrite(w, data)
}

func destinations(tx *sql.Tx) ([]destination, error) {
	rows, err := tx.Query("SELECT id,name,hostname FROM systems ORDER BY normalized")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []destination
	for rows.Next() {
		var d destination
		if err := rows.Scan(&d.ID, &d.Name, &d.Hostname); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}

func pathsFor(tx *sql.Tx, id string) ([]savedPath, error) {
	rows, err := tx.Query(`SELECT e.id,json_extract(e.body,'$.Title'),json_extract(f.value,'$.Path'),e.archived
 FROM entry_systems l JOIN entries e ON e.id=l.entry_id,json_each(e.body,'$.Files') f
 WHERE l.system_id=? AND trim(json_extract(f.value,'$.Path'))<>'' ORDER BY e.id DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []savedPath
	for rows.Next() {
		var p savedPath
		if err := rows.Scan(&p.ID, &p.Title, &p.Path, &p.Archived); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

type selection struct {
	Ticket, Name string
	ID           int64
	Report       scanReport
	Purposes     []string
}

func (s selection) entries() ([]Entry, error) {
	r := s.Report
	if !validReport(r) || len(r.Suggestions) == 0 || len(s.Purposes) != len(r.Suggestions) || normalized(s.Name) == "" || len(s.Name) > 4096 {
		return nil, errors.New("invalid selection")
	}
	files := map[string]File{}
	for _, f := range r.Files {
		file := File{Name: f.Path[strings.LastIndexAny(f.Path, "/\\")+1:], Path: f.Path, Contents: f.Contents, Mode: f.Mode, Owner: f.Owner}
		if strings.HasPrefix(f.Path, "crontab:") || f.Path == "User crontab" {
			file.Name = "crontab"
			file.Note = f.Path
			file.Path = ""
		}
		files[f.ID] = file
	}
	var entries []Entry
	total := 0
	for i, g := range r.Suggestions {
		e := Entry{Title: g.Title, Purpose: s.Purposes[i], Type: g.Type, Platforms: []string{r.Machine.Platform}, Server: s.Name}
		for _, id := range g.Files {
			e.Files = append(e.Files, files[id])
		}
		body, err := json.Marshal(e)
		total += len(body)
		if err != nil || total > 8<<20 || e.validate() != "" {
			return nil, errors.New("invalid entry or selection too large")
		}
		entries = append(entries, e)
	}
	return entries, nil
}

func (a *app) importReview(w http.ResponseWriter, r *http.Request, owner string) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Choose fewer entries. The limit is 8 MiB.", 413)
		return
	}
	var s selection
	if json.Unmarshal(raw, &s, json.RejectUnknownMembers(true)) != nil {
		http.Error(w, "Check the report format.", 400)
		return
	}
	entries, err := s.entries()
	if err != nil {
		http.Error(w, "Check the selected files and titles. Count shared copies toward the 8 MiB limit.", 400)
		return
	}
	tx, err := a.db.Begin()
	if err != nil {
		failure(w)
		return
	}
	defer tx.Rollback()
	if changed(tx.Exec("DELETE FROM reviews WHERE ticket=? AND owner=? AND expires>unixepoch()", s.Ticket, owner)) != nil {
		http.Error(w, "Review unavailable. Check your entries before reopening the report.", 410)
		return
	}
	m := s.Report.Machine
	if s.ID == 0 {
		err = changed(tx.Exec("INSERT INTO systems(name,normalized,hostname,platform,os) VALUES(?,?,?,?,?) ON CONFLICT(normalized) DO NOTHING", s.Name, normalized(s.Name), m.Hostname, m.Platform, m.OS))
	} else {
		var ok bool
		err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM systems WHERE id=? AND name=?)", s.ID, s.Name).Scan(&ok)
		if err == nil && !ok {
			err = conflict
		}
	}
	if errors.Is(err, conflict) {
		http.Error(w, "The machine changed. Reopen the report or choose a different name.", 409)
		return
	}
	if err != nil {
		failure(w)
		return
	}
	var ids []int64
	for _, e := range entries {
		id, err := saveTx(tx, e)
		if err != nil {
			failure(w)
			return
		}
		ids = append(ids, id)
	}
	if tx.Commit() != nil {
		failure(w)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.MarshalWrite(w, ids)
}
