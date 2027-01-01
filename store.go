package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
)

var migrations = []string{`
CREATE TABLE owner(id INTEGER PRIMARY KEY CHECK(id=1), password BLOB NOT NULL);
CREATE TABLE sessions(token TEXT PRIMARY KEY, owner_id INTEGER REFERENCES owner(id), expires INTEGER NOT NULL);
CREATE TABLE entries(id INTEGER PRIMARY KEY AUTOINCREMENT, version INTEGER NOT NULL DEFAULT 1, archived INTEGER NOT NULL DEFAULT 0, modified INTEGER NOT NULL, body TEXT NOT NULL, searchable TEXT NOT NULL);
CREATE INDEX recent ON entries(archived,modified DESC);
`,
	// Version 2 also prevents earlier writers from dropping the new Command field.
	"CREATE INDEX entry_order ON entries(archived,modified DESC,id DESC); DROP INDEX recent;",
	// Version 3 protects Server from older writers.
	"",
}

func normalized(text string) string {
	return strings.Join(strings.Fields(strings.ToLower(text)), " ")
}

func (e Entry) searchText() string {
	fields := e.fields()
	for i, s := range fields {
		fields[i] = normalized(s)
	}
	return strings.Join(fields, "\n")
}

// Read one document at a time, including archived entries. Never rewrite the body.
func rebuildSearch(tx *sql.Tx) error {
	var id int64
	for {
		var body []byte
		err := tx.QueryRow("SELECT id,body FROM entries WHERE id>? ORDER BY id LIMIT 1", id).Scan(&id, &body)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		var e Entry
		if err = json.Unmarshal(body, &e); err != nil {
			return err
		}
		if _, err = tx.Exec("UPDATE entries SET searchable=? WHERE id=?", e.searchText(), id); err != nil {
			return err
		}
	}
}

func openDB(path string) (*sql.DB, error) {
	u := url.URL{Scheme: "file", Path: path}
	db, err := sql.Open("sqlite3", u.String()+"?_pragma=secure_delete(ON)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err = migrate(db, path); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func migrate(db *sql.DB, path string) error {
	var v int
	if err := db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		return err
	}
	if v > len(migrations) {
		return errors.New("database is newer than this build. Use a newer version of AcornKeep")
	}
	for ; v < len(migrations); v++ {
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		if info.Size() > 0 {
			if _, err = db.Exec("VACUUM INTO ?", fmt.Sprintf("%s.v%d.%d.bak", path, v, time.Now().UnixNano())); err != nil {
				return err
			}
		}
		// Compact pages freed by version 1 before changing the schema.
		if v == 1 && info.Size() > 0 {
			if _, err = db.Exec("VACUUM"); err != nil {
				return err
			}
		}
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if _, err = tx.Exec(migrations[v] + fmt.Sprintf("PRAGMA user_version=%d;", v+1)); err != nil {
			tx.Rollback()
			return err
		}
		if v+1 == 2 {
			if err = rebuildSearch(tx); err != nil {
				tx.Rollback()
				return err
			}
		}
		if err = tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

type File struct{ Name, Path, Syntax, Contents, Note, Owner, Mode string }
type Step struct{ Text, Command string }
type Entry struct {
	CommandDescription                   string `json:",omitempty"`
	Server                               string
	ID, Version                          int64
	Archived                             bool
	Title, Purpose, Command, Notes, Type string
	Platforms                            []string
	Files                                []File
	Steps                                [3][]Step
}

var types = []string{"General", "Script", "Scheduled job", "Service", "Config change"}
var platforms = []string{"Linux", "Windows", "macOS", "Other"}
var groups = []string{"Setup steps", "Check it works", "Undo"}

func (e Entry) validate() string {
	if strings.TrimSpace(e.Title) == "" {
		return "Enter a title."
	}
	if !slices.Contains(types, e.Type) {
		return "Choose an entry type."
	}
	for _, p := range e.Platforms {
		if !slices.Contains(platforms, p) {
			return "Choose a listed platform."
		}
	}
	content := strings.TrimSpace(e.Purpose+e.Command+e.CommandDescription+e.Notes) != ""
	for i, f := range e.Files {
		if strings.TrimSpace(f.Name) == "" {
			return fmt.Sprintf("Enter a name for file %d.", i+1)
		}
		if len(f.Contents) > 1<<20 || strings.ContainsRune(f.Contents, 0) {
			return "Use UTF-8 text files up to 1 MiB each."
		}
		content = true
	}
	for i, group := range e.Steps {
		for j, s := range group {
			if strings.TrimSpace(s.Text+s.Command) == "" {
				return fmt.Sprintf("%s: fill in or remove step %d.", groups[i], j+1)
			}
			content = true
		}
	}
	if !content {
		return "Add a command, notes, a purpose, a file or a step."
	}
	return ""
}

func (e Entry) fields() []string {
	a := []string{e.Title, e.Purpose, e.Command, e.CommandDescription, e.Notes, e.Type, e.Server}
	a = append(a, e.Platforms...)
	for _, f := range e.Files {
		a = append(a, f.Name, f.Path, f.Contents, f.Note, f.Owner, f.Mode, f.Syntax)
	}
	for _, g := range e.Steps {
		for _, s := range g {
			a = append(a, s.Text, s.Command)
		}
	}
	return a
}

var conflict = errors.New("This entry changed in another tab. Copy your changes before reloading.")

func changed(r sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return conflict
	}
	return nil
}

func save(db *sql.DB, e Entry) (int64, error) {
	id, v := e.ID, e.Version
	e.ID, e.Version, e.Archived = 0, 0, false
	body, err := json.Marshal(e)
	if err != nil {
		return 0, err
	}
	index := e.searchText()
	now := time.Now().UnixNano()
	if id == 0 {
		r, err := db.Exec("INSERT INTO entries(body,searchable,modified) VALUES(?,?,?)", string(body), index, now)
		if err != nil {
			return 0, err
		}
		return r.LastInsertId()
	}
	return id, changed(db.Exec("UPDATE entries SET body=?,searchable=?,modified=?,version=version+1 WHERE id=? AND version=?", string(body), index, now, id, v))
}

func readEntry(row interface{ Scan(...any) error }) (Entry, error) {
	var e Entry
	var b []byte
	var id, v int64
	var archive bool
	if err := row.Scan(&id, &v, &archive, &b); err != nil {
		return e, err
	}
	err := json.Unmarshal(b, &e)
	e.ID, e.Version, e.Archived = id, v, archive
	return e, err
}

func get(db *sql.DB, id int64) (Entry, error) {
	return readEntry(db.QueryRow("SELECT id,version,archived,body FROM entries WHERE id=?", id))
}

type Result struct {
	Command                              string
	IsCommand                            bool
	ID                                   int64
	Title, Type, Platform, Excerpt, Date string
}

func excerpt(e Entry, q string) (string, bool) {
	fields := e.fields()
	if q == "" {
		fields = []string{e.Purpose, e.Command, e.CommandDescription, e.Notes}
		for _, f := range e.Files {
			fields = append(fields, f.Name)
		}
	}
	terms := []string{q}
	if strings.Contains(q, " ") {
		terms = append(terms, strings.Fields(q)...)
	}
	for _, term := range terms {
		for _, field := range fields {
			if field == "" {
				continue
			}
			text := strings.Join(strings.Fields(field), " ")
			lower := strings.ToLower(text)
			if i := strings.Index(lower, term); i >= 0 {
				start := max(0, utf8.RuneCountInString(lower[:i])-26)
				a := []rune(text)
				end := min(len(a), start+115)
				out := string(a[start:end])
				if start > 0 {
					out = "…" + out
				}
				if end < len(a) {
					out += "…"
				}
				return out, field == e.Command && field != e.Purpose
			}
		}
	}
	return "", false
}

const pageSize = 20

func search(db *sql.DB, q string, archive bool, page int) ([]Result, bool, error) {
	q = normalized(q)
	query := "SELECT id,body,modified FROM entries WHERE archived=?"
	args := []any{archive}
	words := strings.Fields(q)
	if len(words) > 0 {
		query += " AND instr(searchable,?)>0"
		args = append(args, words[0])
	}
	if len(words) > 1 {
		// Keep literal punctuation and avoid generating SQL from arbitrary query text.
		rest, _ := json.Marshal(words[1:])
		query += ` AND NOT EXISTS (SELECT 1 FROM json_each(?) WHERE instr(entries.searchable,value)=0)
 ORDER BY (instr(searchable,?)>0) DESC,`
		args = append(args, string(rest), q)
	} else {
		query += " ORDER BY "
	}
	query += " modified DESC,id DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize+1, page*pageSize)
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	var results []Result
	for rows.Next() {
		if len(results) == pageSize {
			return results, true, nil
		}
		var r Result
		var b []byte
		var t int64
		var e Entry
		if err = rows.Scan(&r.ID, &b, &t); err != nil {
			return nil, false, err
		}
		if err = json.Unmarshal(b, &e); err != nil {
			return nil, false, err
		}
		r.Title = e.Title
		r.Type = e.Type
		r.Platform = strings.Join(e.Platforms, ", ")
		r.Command = e.Command
		r.Excerpt, r.IsCommand = excerpt(e, q)
		r.Date = time.Unix(0, t).Format("Jan 2, 2006")
		results = append(results, r)
	}
	return results, false, rows.Err()
}

func recentServers(db *sql.DB) ([]string, error) {
	rows, err := db.Query("SELECT json_extract(body,'$.Server') FROM entries WHERE archived=0 ORDER BY modified DESC,id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var server sql.NullString
		if err := rows.Scan(&server); err != nil {
			return nil, err
		}
		if strings.TrimSpace(server.String) != "" && !slices.Contains(names, server.String) {
			names = append(names, server.String)
			if len(names) == 5 {
				break
			}
		}
	}
	return names, rows.Err()
}
