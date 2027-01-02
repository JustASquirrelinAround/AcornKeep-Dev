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
	machinesPerPage = 8
	initialRows     = 8
	batch           = 20
)

type Machine struct {
	SystemArt
	Key, URL    string
	newest      bool
	Results     []Result
	Next, Label string
	ids         []int64
	phrase      bool
}

func (m Machine) Count() int   { return len(m.ids) }
func (m Machine) Nuts() int    { return min(m.Count(), 15) }
func (m Machine) Pile() [2]int { return art.Acorns[m.Nuts()-1] }
func validKey(key string) bool {
	return key == "all" || len(key) == 16 && strings.Trim(key, "0123456789abcdef") == ""
}

type Browse struct {
	Review                                   bool
	Waiting                                  int
	Selected                                 string
	Shelf                                    []*Machine
	Total                                    int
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
	if p.Review {
		q.Set("notes", "1")
	}
	if p.Selected != "" {
		q.Set("machine", p.Selected)
	}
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
func (p Page) FirstMachine() int { return p.Page*machinesPerPage + 1 }
func (p Page) LastMachine() int  { return p.Page*machinesPerPage + len(p.Groups) }
func (p Page) Clear() string     { p.Q = ""; p.Page = 0; p.Open = nil; return p.ListLink() }
func (p Page) AllLink() string   { p.Selected = "all"; return p.Clear() }
func (p Page) MachineLink(key string, page int) string {
	if p.Q == "" && !p.Review {
		p.Selected = key
	}
	link := p.link("/", 0, page, nil)
	if p.Q != "" || p.Review {
		link += "#machine-" + key
	}
	return link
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

func machines(tx *sql.Tx, q string, archive, review bool) ([]*Machine, error) {
	query := "SELECT entries.id,coalesce(s.name,''),coalesce(s.id,0),"
	args := []any{}
	words := strings.Fields(q)
	if len(words) > 1 {
		query += "instr(searchable,?)>0"
		args = append(args, q)
	} else {
		query += "1"
	}
	query += " FROM entries LEFT JOIN entry_systems l ON entries.id=l.entry_id LEFT JOIN systems s ON s.id=l.system_id WHERE archived=?"
	args = append(args, archive)
	if review {
		query += " AND EXISTS (SELECT 1 FROM phone_notes WHERE entry_id=entries.id)"
	}
	if len(words) > 0 {
		query += " AND instr(searchable,?)>0"
		args = append(args, words[0])
	}
	if len(words) > 1 {
		rest, _ := json.Marshal(words[1:])
		query += " AND NOT EXISTS (SELECT 1 FROM json_each(?) WHERE instr(entries.searchable,value)=0)"
		args = append(args, string(rest))
	}
	query += " ORDER BY 4 DESC,modified DESC,entries.id DESC"
	rows, err := tx.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byID := map[int64]*Machine{}
	var groups []*Machine
	for rows.Next() {
		var id, systemID int64
		var server string
		var phrase bool
		if err = rows.Scan(&id, &server, &systemID, &phrase); err != nil {
			return nil, err
		}
		key := normalized(server)
		m := byID[systemID]
		if m == nil {
			m = &Machine{SystemArt: SystemArt{Name: server, ID: systemID}, Key: key, phrase: phrase, newest: len(groups) == 0}
			byID[systemID] = m
			groups = append(groups, m)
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
	if m := byID[0]; m != nil {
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
	if p.Review {
		p.Selected = "all"
	}
	if !p.Archive {
		if err = tx.QueryRow("SELECT count(DISTINCT entry_id) FROM phone_notes JOIN entries ON entries.id=entry_id WHERE archived=0").Scan(&p.Waiting); err != nil {
			return err
		}
	}
	groups, err := machines(tx, q, p.Archive, p.Review)
	if err != nil {
		return err
	}
	p.Q = strings.TrimSpace(p.Q)
	systems, err := systemArt(tx, "")
	if err != nil {
		return err
	}
	byID := make(map[int64]SystemArt)
	for _, s := range systems {
		byID[s.ID] = s
	}
	p.Shelf = groups
	p.Total = 0
	selected, latest := -1, 0
	for i, m := range groups {
		if m.ID != 0 {
			m.SystemArt = byID[m.ID]
		}
		p.Total += m.Count()
		m.Key = digest(m.Key)[:16]
		if m.Key == p.Selected {
			selected = i
		}
		if m.newest {
			latest = i
		}
		m.URL = p.MachineLink(m.Key, i/machinesPerPage)
	}
	if p.Q == "" && p.Selected != "all" && len(groups) > 0 {
		if selected < 0 {
			selected = latest
		}
		p.Selected = groups[selected].Key
		p.Page = selected / machinesPerPage
	}
	p.Previous, p.Next = "", ""
	p.Page = min(p.Page, (len(groups)-1)/machinesPerPage)
	start := p.Page * machinesPerPage
	end := min(start+machinesPerPage, len(groups))
	if start > 0 && (q != "" || p.Selected == "all") {
		p.Previous = p.link("/", 0, p.Page-1, nil)
		p.PreviousNames = machineNames(groups[start-machinesPerPage:])
	}
	if end < len(groups) && (q != "" || p.Selected == "all") {
		p.Next = p.link("/", 0, p.Page+1, nil)
		p.NextNames = machineNames(groups[end:])
	}
	p.Groups = groups[start:end]
	if p.Q == "" && selected >= 0 {
		p.Groups = groups[selected : selected+1]
	}
	requested := p.Open
	p.Open = map[string]int{}
	for _, m := range p.Groups {

		if n := requested[m.Key]; n > initialRows && len(m.ids) > initialRows+1 && n < len(m.ids)+batch {
			p.Open[m.Key] = n
		}
	}
	stmt, err := tx.Prepare("SELECT body, EXISTS(SELECT 1 FROM phone_notes WHERE entry_id=entries.id) FROM entries WHERE id=?")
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
			var waiting bool
			if err := stmt.QueryRow(id).Scan(&raw, &waiting); err != nil {
				return err
			}
			if err := json.Unmarshal(raw, &e); err != nil {
				return err
			}
			r := result(id, e, q)
			r.Waiting = waiting && !p.Archive
			m.Results = append(m.Results, r)
		}
	}
	return tx.Commit()
}

type Result struct {
	Waiting                                           bool
	Icon                                              string
	SetupCount, FileCount                             int
	Summary                                           string
	ID                                                int64
	Title, Command, Preview, Excerpt, Found, Overflow string
}

func result(id int64, e Entry, q string) Result {
	r := Result{Icon: e.Icon(), ID: id, Title: e.Title, Command: e.Command, Preview: e.Command, SetupCount: len(e.Steps[0])}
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
	r.FileCount = len(e.Files)
	title := normalized(e.Title)
	for _, text := range []string{e.Purpose, e.CommandDescription, e.Notes} {
		if clean := normalized(text); clean != "" && clean != title {
			r.Summary = excerpt([]string{text}, "")
			break
		}
	}
	if r.Summary == "" && len(e.Files) > 0 {
		r.Summary = excerpt([]string{e.Files[0].Name}, "")
	}
	if r.Summary == "" && e.Command != "" {
		r.Summary = excerpt([]string{e.Command}, "")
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
