package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"
)

type phoneNote struct {
	ID   int64
	Text string
}

func pendingNotes(tx *sql.Tx, id int64) ([]phoneNote, error) {
	rows, err := tx.Query("SELECT id,text FROM phone_notes WHERE entry_id=? ORDER BY id", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var notes []phoneNote
	for rows.Next() {
		var n phoneNote
		if err := rows.Scan(&n.ID, &n.Text); err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	return notes, rows.Err()
}

// Use the same snapshot for the reminder and the version sent with Mark reviewed.
func entryWithNotes(db *sql.DB, id int64) (Entry, []phoneNote, error) {
	tx, err := db.Begin()
	if err != nil {
		return Entry{}, nil, err
	}
	defer tx.Rollback()
	e, err := readEntry(tx.QueryRow("SELECT id,version,archived,body FROM entries WHERE id=?", id))
	if err != nil || e.Archived {
		return e, nil, err
	}
	notes, err := pendingNotes(tx, id)
	return e, notes, err
}

func lineFeeds(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}
func pruneNotes(tx *sql.Tx, id int64, body string) error {
	notes, err := pendingNotes(tx, id)
	if err != nil || len(notes) == 0 {
		return err
	}
	body = lineFeeds(body)
	// Each identical pending note needs its own occurrence in the edited text.
	offsets := map[string]int{}
	for _, n := range notes {
		text := lineFeeds(n.Text)
		start := offsets[text]
		if pos := strings.Index(body[start:], text); pos >= 0 {
			offsets[text] = start + pos + len(text)
		} else if _, err = tx.Exec("DELETE FROM phone_notes WHERE id=?", n.ID); err != nil {
			return err
		}
	}
	return nil
}

type noteRequest struct {
	Text, Key string
	Version   int64
}

// Both operations serialize with saves on the notebook's single SQLite connection.
func (a *app) noteAction(w http.ResponseWriter, r *http.Request, id int64) bool {
	fail := func(status int, msg string) bool { http.Error(w, msg, status); return false }
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return fail(413, "Reduce the entry size to 8 MiB or less.")
	}
	var input noteRequest
	if !utf8.Valid(raw) || json.Unmarshal(raw, &input) != nil || len(input.Key) > 100 {
		return fail(400, "Check the note and try again.")
	}
	tx, err := a.db.Begin()
	if err != nil {
		failure(w)
		return false
	}
	defer tx.Rollback()
	e, err := readEntry(tx.QueryRow("SELECT id,version,archived,body FROM entries WHERE id=?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return fail(404, "This entry no longer exists.")
	}
	if err != nil {
		failure(w)
		return false
	}
	if e.Archived {
		return fail(409, "This entry is archived. Restore it on a computer first.")
	}
	if r.URL.Path == "/note-done" {
		if e.Version != input.Version {
			return fail(409, "This entry changed. Reload it to review the latest notes.")
		}
		if _, err = tx.Exec("DELETE FROM phone_notes WHERE entry_id=?", id); err != nil || tx.Commit() != nil {
			failure(w)
			return false
		}
		w.WriteHeader(http.StatusNoContent)
		return false
	}
	if strings.TrimSpace(input.Text) == "" {
		return fail(422, "Write a note first.")
	}
	if input.Key == "" {
		input.Key = random()
	}
	var prior string
	err = tx.QueryRow("SELECT text FROM phone_notes WHERE entry_id=? AND request_key=?", id, input.Key).Scan(&prior)
	if err == nil {
		if prior != input.Text {
			return fail(409, "The original note was saved. Reload before adding another.")
		}
		return true
	}
	if !errors.Is(err, sql.ErrNoRows) {
		failure(w)
		return false
	}
	if e.Notes != "" {
		e.Notes += "\n\n"
	}
	e.Notes += input.Text
	body, err := json.Marshal(e)
	if err != nil || len(body) > 8<<20 {
		return fail(413, "Reduce the entry size to 8 MiB or less.")
	}
	if _, err = saveTx(tx, e); err != nil {
		failure(w)
		return false
	}
	if _, err = tx.Exec("INSERT INTO phone_notes(entry_id,text,request_key) VALUES(?,?,?)", id, input.Text, input.Key); err != nil || tx.Commit() != nil {
		failure(w)
		return false
	}
	return true
}
