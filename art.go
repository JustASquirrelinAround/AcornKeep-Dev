package main

import (
	"database/sql"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

type Illustration struct {
	ID, Label     string
	Width, Height int
}
type artCatalog struct {
	Machines, Colors, Pictures []Illustration
	Acorns                     [][2]int
	MachineRules, PictureRules [][2]string
	Platforms                  map[string]string
}

var art = func() artCatalog {
	var a artCatalog
	raw, err := files.ReadFile("web/art.json")
	if err != nil {
		panic(err)
	}
	if err = json.Unmarshal(raw, &a); err != nil {
		panic(err)
	}
	return a
}()

type rule struct {
	id      string
	pattern *regexp.Regexp
}

func rules(pairs [][2]string) []rule {
	var out []rule
	for _, pair := range pairs {
		out = append(out, rule{pair[0], regexp.MustCompile(pair[1])})
	}
	return out
}

var machineRules = rules(art.MachineRules)
var jobRules = rules(art.PictureRules)
var letters = regexp.MustCompile("[^a-z]+")
var numbers = regexp.MustCompile("[^a-z0-9]+")

func validArt(list []Illustration, id string) bool {
	return id == "" || slices.ContainsFunc(list, func(a Illustration) bool { return a.ID == id })
}

type Style struct{ Drawing, Color string }

func (s Style) valid() bool {
	return validArt(art.Machines, s.Drawing) && validArt(art.Colors, s.Color)
}

type SystemArt struct {
	ID             int64
	Name, Platform string
	Style
}

func (s SystemArt) Guess() string {
	name := strings.ToLower(s.Name)
	a, b := strings.TrimSpace(letters.ReplaceAllString(name, " ")), strings.TrimSpace(numbers.ReplaceAllString(name, " "))
	for _, r := range machineRules {
		if r.pattern.MatchString(a) || r.pattern.MatchString(b) {
			return r.id
		}
	}
	if id := art.Platforms[s.Platform]; id != "" {
		return id
	}
	return "mini"
}
func (s SystemArt) Shape() Illustration {
	id := s.Drawing
	if id == "" {
		id = s.Guess()
	}
	for _, m := range art.Machines {
		if m.ID == id {
			return m
		}
	}
	return Illustration{}
}
func (s SystemArt) Paint() string {
	if s.Color != "" {
		return s.Color
	}
	return "brown"
}

func (e Entry) Icon() string {
	if e.Picture != "" {
		return e.Picture
	}
	if e.Type == "Scheduled job" {
		return "clock"
	}
	if e.Command == "" {
		if len(e.Files) > 0 {
			return "folder"
		}
		return "note"
	}
	text := strings.ToLower(e.Title + " " + e.Command)
	for _, r := range jobRules {
		if r.pattern.MatchString(text) {
			return r.id
		}
	}
	return "prompt"
}

// Prefer the system's platform. Older entries may only have it in their body.
const artQuery = `SELECT s.id,s.name,s.drawing,s.color,coalesce(nullif(s.platform,''),(
 SELECT json_extract(e.body,'$.Platforms[0]') FROM entry_systems l JOIN entries e ON e.id=l.entry_id
 WHERE l.system_id=s.id AND json_array_length(e.body,'$.Platforms')=1
 ORDER BY e.modified DESC,e.id DESC LIMIT 1),'') FROM systems s`

func systemArt(db interface {
	Query(string, ...any) (*sql.Rows, error)
}, name string) ([]SystemArt, error) {
	query := artQuery
	var args []any
	if name != "" {
		query += " WHERE s.normalized=?"
		args = append(args, normalized(name))
	}
	rows, err := db.Query(query+" ORDER BY s.normalized", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SystemArt{}
	for rows.Next() {
		var s SystemArt
		if err = rows.Scan(&s.ID, &s.Name, &s.Drawing, &s.Color, &s.Platform); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
