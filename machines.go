package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

const (
	machinesPerPage = 5
	initialRows     = 5
	batch           = 20
)

type Machine struct {
	Name, Key   string
	Results     []Result
	Next, Label string
	ids         []int64
	phrase      bool
	latest      int64
}

type Browse struct {
	Page                                     int
	Groups                                   []*Machine
	Previous, Next, PreviousNames, NextNames string
	Open                                     map[string]int
}

// Machine identifiers are short, stable across changes in spelling and safe in URLs.
func expanded(values []string) map[string]int {
	open := make(map[string]int)
	for _, v := range values[:min(len(values), machinesPerPage)] {
		if len(v) > 24 {
			continue
		}
		key, n, ok := strings.Cut(v, ".")
		if !ok || len(key) != 16 || strings.Trim(key, "0123456789abcdef") != "" {
			continue
		}
		count, err := strconv.Atoi(n)
		if err == nil && count > initialRows && count <= 1000005 && (count-initialRows)%batch == 0 {
			open[key] = count
		}
	}
	return open
}

func (p Page) link(path string, id int64, page int, open map[string]int) string {
	q := url.Values{"q": {p.Q}, "page": {strconv.Itoa(page)}}
	if p.Archive {
		q.Set("archive", "1")
	}
	if id > 0 {
		q.Set("id", strconv.FormatInt(id, 10))
	}
	for _, k := range slices.Sorted(maps.Keys(open)) {
		q.Add("more", k+"."+strconv.Itoa(open[k]))
	}
	return path + "?" + q.Encode()
}
func (p Page) EntryLink(id int64) string { return p.link("/entry", id, p.Page, p.Open) }
func (p Page) EditLink() string          { return p.link("/edit", p.Entry.ID, p.Page, p.Open) }
func (p Page) ListLink() string          { return p.link("/", 0, p.Page, p.Open) }

// Compare digit runs by length then value, without an integer overflow limit.
func natural(a, b string) int {
	original := strings.Compare(a, b)
	digits := func(s string) int {
		i := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		return i
	}
	for len(a) > 0 && len(b) > 0 {
		i, j := digits(a), digits(b)
		if i > 0 && j > 0 {
			x, y := strings.TrimLeft(a[:i], "0"), strings.TrimLeft(b[:j], "0")
			if len(x) != len(y) {
				return len(x) - len(y)
			}
			if x != y {
				return strings.Compare(x, y)
			}
			a, b = a[i:], b[j:]
		} else {
			if a[0] != b[0] {
				return int(a[0]) - int(b[0])
			}
			a, b = a[1:], b[1:]
		}
	}
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	return original
}

func machines(tx *sql.Tx, q string, archive bool) ([]*Machine, error) {
	query := "SELECT id,coalesce(json_extract(body,'$.Server'),''),modified,"
	args := []any{}
	words := strings.Fields(q)
	if len(words) > 1 {
		query += "instr(searchable,?)>0"
		args = append(args, q)
	} else {
		query += "1"
	}
	query += " FROM entries WHERE archived=?"
	args = append(args, archive)
	if len(words) > 0 {
		query += " AND instr(searchable,?)>0"
		args = append(args, words[0])
	}
	if len(words) > 1 {
		rest, _ := json.Marshal(words[1:])
		query += " AND NOT EXISTS (SELECT 1 FROM json_each(?) WHERE instr(entries.searchable,value)=0)"
		args = append(args, string(rest))
	}
	query += " ORDER BY 4 DESC,modified DESC,id DESC"
	rows, err := tx.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byName := map[string]*Machine{}
	var groups []*Machine
	for rows.Next() {
		var id, modified int64
		var server string
		var phrase bool
		if err = rows.Scan(&id, &server, &modified, &phrase); err != nil {
			return nil, err
		}
		key := normalized(server)
		m := byName[key]
		if m == nil {
			m = &Machine{Key: key, phrase: phrase}
			byName[key] = m
			groups = append(groups, m)
		}
		if len(m.ids) == 0 || modified > m.latest {
			m.Name = strings.Join(strings.Fields(server), " ")
			m.latest = modified
		}
		m.ids = append(m.ids, id)
	}
	slices.SortFunc(groups, func(a, b *Machine) int {
		if a.phrase != b.phrase {
			if a.phrase {
				return -1
			}
			return 1
		}
		if a.Key == "" && b.Key != "" {
			return 1
		}
		if b.Key == "" && a.Key != "" {
			return -1
		}
		return natural(a.Key, b.Key)
	})
	if m := byName[""]; m != nil && len(groups) > 1 {
		m.Name = "No machine set"
	}
	return groups, rows.Err()
}

func machineNames(groups []*Machine) string {
	var names []string
	for _, m := range groups[:min(len(groups), machinesPerPage)] {
		names = append(names, m.Name)
	}
	return strings.Join(names, ", ")
}

func (p *Page) browse(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	q := normalized(p.Q)
	groups, err := machines(tx, q, p.Archive)
	if err != nil {
		return err
	}
	p.Page = min(p.Page, (len(groups)-1)/machinesPerPage)
	start := p.Page * machinesPerPage
	end := min(start+machinesPerPage, len(groups))
	if start > 0 {
		p.Previous = p.link("/", 0, p.Page-1, nil)
		p.PreviousNames = machineNames(groups[start-machinesPerPage:])
	}
	if end < len(groups) {
		p.Next = p.link("/", 0, p.Page+1, nil)
		p.NextNames = machineNames(groups[end:])
	}
	p.Groups = groups[start:end]
	requested := p.Open
	p.Open = map[string]int{}
	for _, m := range p.Groups {
		m.Key = digest(m.Key)[:16]
		if n := requested[m.Key]; n > initialRows && len(m.ids) > initialRows+1 && n < len(m.ids)+batch {
			p.Open[m.Key] = n
		}
	}
	stmt, err := tx.Prepare("SELECT body FROM entries WHERE id=?")
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, m := range p.Groups {
		n := min(len(m.ids), max(initialRows, p.Open[m.Key]))
		if n == initialRows && len(m.ids) == initialRows+1 {
			n++
		}
		left := len(m.ids) - n
		prior := p.Open[m.Key]
		if left > 0 {
			m.Label = fmt.Sprintf("Show %d more", min(batch, left))
			if left > batch {
				m.Label += fmt.Sprintf(" of %d", left)
			}
			p.Open[m.Key] = n + batch
		} else if prior > 0 {
			m.Label = "Show fewer"
			delete(p.Open, m.Key)
		}
		if m.Label != "" {
			m.Next = p.ListLink()
		}
		if prior > 0 {
			p.Open[m.Key] = prior
		} else {
			delete(p.Open, m.Key)
		}
		for _, id := range m.ids[:n] {
			var raw []byte
			var e Entry
			if err := stmt.QueryRow(id).Scan(&raw); err != nil {
				return err
			}
			if err := json.Unmarshal(raw, &e); err != nil {
				return err
			}
			m.Results = append(m.Results, result(id, e, q))
		}
	}
	return tx.Commit()
}

type Result struct {
	SetupCount                                        int
	ID                                                int64
	Title, Command, Preview, Excerpt, Found, Overflow string
}

func result(id int64, e Entry, q string) Result {
	r := Result{ID: id, Title: e.Title, Command: e.Command, Preview: e.Command, SetupCount: len(e.Steps[0])}
	if r.Preview == "" {
		r.Preview = e.Notes
	}
	if r.Preview == "" {
		r.Preview = e.Purpose
	}
	if r.Preview == "" {
		var names []string
		for _, f := range e.Files {
			names = append(names, f.Name)
		}
		r.Preview = strings.Join(names, ", ")
	}
	if q == "" {
		return r
	}
	r.Excerpt = excerpt(e.fields(), q)
	visible := normalized(e.Title + " " + e.Server)
	for _, term := range strings.Fields(q) {
		if strings.Contains(visible, term) {
			continue
		}
		if strings.Contains(normalized(r.Preview), term) {
			r.Overflow = "Found: " + excerpt([]string{r.Preview}, term)
			continue
		}
		for _, file := range e.Files {
			if snippet := fileMatch(file, term); snippet != "" {
				r.Found = "Found in " + file.Name + ": " + snippet
				return r
			}
		}
		if !strings.Contains(normalized(r.Excerpt), term) {
			r.Excerpt = excerpt(e.fields(), term)
		}
		r.Found = "Found: " + r.Excerpt
		break
	}
	return r
}

// Show the matching configuration line without spilling into adjacent settings.
func fileMatch(f File, term string) string {
	if snippet := excerpt([]string{f.Name, f.Path, f.Note, f.Owner, f.Mode, f.Syntax}, term); snippet != "" {
		return snippet
	}
	for line := range strings.Lines(f.Contents) {
		if strings.Contains(strings.ToLower(line), term) {
			return excerpt([]string{line}, term)
		}
	}
	return ""
}
