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
	`CREATE TABLE systems(id INTEGER PRIMARY KEY, name TEXT NOT NULL, normalized TEXT UNIQUE NOT NULL,
	hostname TEXT NOT NULL DEFAULT '', platform TEXT NOT NULL DEFAULT '', os TEXT NOT NULL DEFAULT '');
	CREATE TABLE entry_systems(entry_id INTEGER PRIMARY KEY REFERENCES entries(id) ON DELETE CASCADE,
	system_id INTEGER NOT NULL REFERENCES systems(id) ON DELETE CASCADE);
	CREATE INDEX system_entries ON entry_systems(system_id);`,
	`ALTER TABLE systems ADD COLUMN drawing TEXT NOT NULL DEFAULT '';
 ALTER TABLE systems ADD COLUMN color TEXT NOT NULL DEFAULT '';`,
	`CREATE TABLE phone_notes(
 id INTEGER PRIMARY KEY, entry_id INTEGER NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
 text TEXT NOT NULL, request_key TEXT NOT NULL, UNIQUE(entry_id,request_key));
 CREATE INDEX phone_notes_order ON phone_notes(entry_id,id);`,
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
		if v+1 == 4 {
			if err = migrateSystems(tx); err != nil {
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
	Picture                              string `json:",omitempty"`
	newStyle                             Style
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
	if !validArt(art.Pictures, e.Picture) || !e.newStyle.valid() {
		return "Choose a listed drawing, color or picture."
	}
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
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	id, err := saveTx(tx, e)
	if err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

func saveTx(tx *sql.Tx, e Entry) (int64, error) {
	id, v := e.ID, e.Version
	e.ID, e.Version, e.Archived = 0, 0, false
	body, err := json.Marshal(e)
	if err != nil {
		return 0, err
	}
	index := e.searchText()
	now := time.Now().UnixNano()
	if id == 0 {
		r, err := tx.Exec("INSERT INTO entries(body,searchable,modified) VALUES(?,?,?)", string(body), index, now)
		if err != nil {
			return 0, err
		}
		id, err = r.LastInsertId()
	} else {
		err = changed(tx.Exec("UPDATE entries SET body=?,searchable=?,modified=?,version=version+1 WHERE id=? AND version=?", string(body), index, now, id, v))
	}
	if err != nil {
		return 0, err
	}
	if e.newStyle != (Style{}) && normalized(e.Server) != "" {
		name := strings.Join(strings.Fields(e.Server), " ")
		if _, err := tx.Exec("INSERT INTO systems(name,normalized,drawing,color) VALUES(?,?,?,?) ON CONFLICT(normalized) DO NOTHING", name, normalized(name), e.newStyle.Drawing, e.newStyle.Color); err != nil {
			return 0, err
		}
	}
	if v > 0 {
		if err := pruneNotes(tx, id, e.Notes); err != nil {
			return 0, err
		}
	}
	return id, linkSystem(tx, id, e.Server)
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

func excerpt(fields []string, q string) string {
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
				return out
			}
		}
	}
	return ""
}

func recentServers(db *sql.DB) ([]string, error) { return serverNames(db, 5) }
func serverNames(db *sql.DB, limit int) ([]string, error) {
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
			if len(names) == limit {
				break
			}
		}
	}
	return names, rows.Err()
}
