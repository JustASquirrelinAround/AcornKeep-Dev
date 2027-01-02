package main

import (
	"bytes"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

//go:embed web
var files embed.FS
var assets, _ = fs.Sub(files, "web")
var templates = template.Must(template.New("app").Funcs(template.FuncMap{
	"art":  func() artCatalog { return art },
	"json": func(v any) string { b, _ := json.Marshal(v); return string(b) },
	"join": strings.Join, "same": func(a, b string) bool { return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b)) },
	"inc": func(i int) int { return i + 1 }, "dec": func(i int) int { return i - 1 },
}).ParseFS(assets, "*.html"))

type Page struct {
	CSRF, Mode, Error, Q, ScanScheme string
	Expired, Signed, Archive         bool
	Browse
	Entry       Entry
	Servers     []string
	Systems     []SystemArt
	Device      SystemArt
	Pending     []phoneNote
	DuplicateID int64

	ArchivedID, ArchivedVersion int64
}

func (p Page) EditorOptions() map[string]any {
	return map[string]any{"types": types, "platforms": platforms, "systems": p.Systems}
}

func render(w http.ResponseWriter, p Page) { renderStatus(w, p, http.StatusOK) }

func (p Page) problem(w http.ResponseWriter, status int, message string) {
	p.Mode = "problem"
	p.Error = message
	renderStatus(w, p, status)
}

func renderStatus(w http.ResponseWriter, p Page, status int) {
	var out bytes.Buffer
	if err := templates.ExecuteTemplate(&out, "app.html", p); err != nil {
		http.Error(w, "Page unavailable. Try reloading.", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	out.WriteTo(w)
}

func (a *app) entries(w http.ResponseWriter, r *http.Request, p Page) {
	q := r.URL.Query()
	path := r.URL.Path
	if r.Method == "POST" && path == "/save" {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Reduce the entry size to 8 MiB or less.", 413)
			return
		}
		var input struct {
			Entry
			Style
		}
		if !utf8.Valid(raw) || json.Unmarshal(raw, &input) != nil {
			http.Error(w, "Check that your text is valid UTF-8.", 400)
			return
		}
		e := input.Entry
		e.newStyle = input.Style
		if msg := e.validate(); msg != "" {
			http.Error(w, msg, 422)
			return
		}
		id, err := save(a.db, e)
		if errors.Is(err, conflict) {
			http.Error(w, err.Error(), 409)
			return
		}
		if err != nil {
			failure(w)
			return
		}
		fmt.Fprint(w, id)
		return
	}
	id, _ := strconv.ParseInt(q.Get("id"), 10, 64)
	if r.Method == "POST" && (path == "/note" || path == "/note-done") {
		if !a.noteAction(w, r, id) {
			return
		}
		// Render the authoritative entry, including any concurrent desktop edits.
		path = "/entry"
	} else if r.Method == "POST" {
		v := r.PostForm.Get("version")
		var err error
		switch path {
		case "/machine":
			style := Style{r.PostForm.Get("drawing"), r.PostForm.Get("color")}
			if !style.valid() {
				http.Error(w, "Choose a listed drawing and color.", 422)
				return
			}
			var name string
			err = a.db.QueryRow("UPDATE systems SET drawing=?,color=? WHERE id=? RETURNING name", style.Drawing, style.Color, id).Scan(&name)
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "Machine no longer exists.", 404)
				return
			}
			if err != nil {
				failure(w)
				return
			}
			p.Archive = q.Get("archive") == "1"
			p.Selected = digest(normalized(name))[:16]
			http.Redirect(w, r, p.ListLink(), 303)
			return
		case "/archive", "/restore":
			err = changed(a.db.Exec("UPDATE entries SET archived=?,version=version+1 WHERE id=? AND version=?", path == "/archive", id, v))
		case "/delete":
			if r.PostForm.Get("confirm") != "yes" {
				p.problem(w, 400, "Confirm deletion first.")
				return
			}
			err = changed(a.db.Exec("DELETE FROM entries WHERE id=? AND version=? AND archived=1", id, v))
		default:
			p.problem(w, 404, "This page or entry could not be found.")
			return
		}
		if errors.Is(err, conflict) {
			p.problem(w, 409, "The entry changed or was deleted. Open the list and try again.")
			return
		}
		if err != nil {
			failure(w)
			return
		}
		target := "/"
		if path == "/archive" {
			version, _ := strconv.ParseInt(v, 10, 64)
			target = fmt.Sprintf("/?archived=%d&version=%d", id, version+1)
		}
		if path == "/delete" {
			target = "/?archive=1"
		}
		http.Redirect(w, r, target, 303)
		return
	}
	p.Archive = q.Get("archive") == "1"
	p.Review = q.Get("notes") == "1" && !p.Archive
	p.Q = q.Get("q")
	if len(p.Q) > 4096 {
		p.Q = ""
	}
	p.Selected = q.Get("machine")
	if !validKey(p.Selected) {
		p.Selected = ""
	}
	p.Open = expanded(q["more"])
	p.Page, _ = strconv.Atoi(q.Get("page"))
	if p.Page < 0 || p.Page > 1000000 {
		p.Page = 0
	}
	switch path {
	case "/login", "/setup":
		http.Redirect(w, r, "/", 303)
		return
	case "/":
		p.Mode = "list"
		if !q.Has("machine") && !q.Has("page") && !p.Archive {
			if c, err := r.Cookie("akMachine"); err == nil && validKey(c.Value) {
				p.Selected = c.Value
			}
		}
		if n, _ := strconv.ParseInt(q.Get("archived"), 10, 64); n > 0 {
			e, err := get(a.db, n)
			if err == nil && e.Archived && strconv.FormatInt(e.Version, 10) == q.Get("version") {
				p.ArchivedID, p.ArchivedVersion = n, e.Version
			}
		}
		var err error
		err = p.browse(a.db)
		if err != nil {
			failure(w)
			return
		}
	case "/scan":
		p.Mode = "scan"
		p.ScanScheme = scanScheme(r)
		var err error
		if p.Servers, err = serverNames(a.db, 0); err != nil {
			failure(w)
			return
		}
	case "/new":
		p.Mode = "editor"
		p.Entry.Type = "General"
	case "/entry", "/edit", "/duplicate", "/download":
		e, pending, err := entryWithNotes(a.db, id)
		if errors.Is(err, sql.ErrNoRows) {
			p.problem(w, 404, "This page or entry could not be found.")
			return
		}
		if err != nil {
			failure(w)
			return
		}
		p.Archive = e.Archived
		p.Mode = "detail"
		if path == "/download" {
			i, err := strconv.Atoi(q.Get("file"))
			if err != nil || i < 0 || i >= len(e.Files) {
				p.problem(w, 404, "This page or entry could not be found.")
				return
			}
			f := e.Files[i]
			name := strings.Map(func(c rune) rune {
				if c < 32 || c == 127 || c == '/' || c == '\\' {
					return '_'
				}
				return c
			}, f.Name)
			w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
			w.Header().Set("Content-Type", "application/octet-stream")
			io.WriteString(w, f.Contents)
			return
		}
		if !e.Archived && path != "/duplicate" {
			p.Pending = pending
		}
		if path == "/duplicate" {
			p.DuplicateID = id
			e.ID = 0
			e.Version = 0
			e.Archived = false
			e.Title = "Copy of " + e.Title
		}
		if path != "/entry" {
			p.Mode = "editor"
		}
		p.Entry = e
		if path == "/entry" && normalized(e.Server) != "" {
			systems, err := systemArt(a.db, e.Server)
			if err != nil {
				failure(w)
				return
			}
			if len(systems) > 0 {
				p.Device = systems[0]
			}
		}
	default:
		p.problem(w, 404, "This page or entry could not be found.")
		return
	}
	if p.Mode == "editor" {
		var err error
		if p.Systems, err = systemArt(a.db, ""); err != nil {
			failure(w)
			return
		}
	}
	render(w, p)
}
func (p Page) ScanScripts() map[string]string {
	m := map[string]string{}
	for _, name := range []string{"unix.py", "windows.ps1", "send.py", "save.py", "send.ps1", "save.ps1"} {
		m[name] = p.Script(name)
	}
	return m
}
func (p Page) ScanOptions() []string { return []string{"jobs", "cron", "linked", "local"} }
