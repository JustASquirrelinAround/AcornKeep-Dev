package main

import (
	"path/filepath"
	"slices"
	"strings"
)

// Assemble suggestions only from files that passed the scanner's checks.
// A timer may share a service, and unrelated jobs can call the same script.
func (s *linuxScanner) groupFiles() {
	files := s.report.Files
	singles := s.report.Suggestions
	byPath := map[string]int{}
	overrides := map[string][]int{}
	for i, f := range files {
		byPath[f.Path] = i
		dir := filepath.Dir(f.Path)
		if strings.HasSuffix(dir, ".service.d") || strings.HasSuffix(dir, ".timer.d") {
			unit := strings.TrimSuffix(dir, ".d")
			overrides[unit] = append(overrides[unit], i)
		}
	}
	used := make([]bool, len(files))
	groups := []suggestion{}
	for _, kind := range []string{"timer", "job", "other"} {
		for i, f := range files {
			if used[i] {
				continue
			}
			item := singles[i]
			timer := item.Type == "Scheduled job" && strings.HasSuffix(f.Path, ".timer") && strings.Contains(f.Path, "/systemd/")
			if kind == "timer" && !timer || kind == "job" && item.Type != "Service" && item.Type != "Scheduled job" {
				continue
			}
			members := []int{i}
			members = append(members, overrides[f.Path]...)
			if timer {
				target := strings.TrimSuffix(filepath.Base(f.Path), ".timer") + ".service"
				for _, n := range members {
					if v, ok := unitValue(files[n].Contents, "Timer", "Unit"); ok {
						target = v
					}
				}
				if strings.HasSuffix(target, ".service") && filepath.Base(target) == target {
					path := filepath.Join(filepath.Dir(f.Path), target)
					if n, ok := byPath[path]; ok && singles[n].Type == "Service" {
						members = append(members, n)
						members = append(members, overrides[path]...)
					}
				}
			}
			// Keep the primary job first, then overrides and direct references.
			ids := []string{}
			include := func(n int) {
				if len(ids) < 100 && !slices.Contains(ids, files[n].ID) {
					ids = append(ids, files[n].ID)
					used[n] = true
				}
			}
			for _, n := range members {
				include(n)
			}
			for _, n := range members {
				if len(ids) >= 100 {
					break
				}
				for _, path := range s.referencesByID[files[n].ID] {
					if j, ok := byPath[path]; ok && singles[j].Type == "Script" {
						include(j)
					}
				}
			}
			if timer || item.Type == "Service" {
				for _, n := range members {
					if description, ok := unitValue(files[n].Contents, "Unit", "Description"); ok && description != "" && len([]rune(description)) <= 255 {
						item.Title = description
						break
					}
				}
			}
			item.Files = ids
			groups = append(groups, item)
		}
	}
	s.report.Suggestions = groups
}

func unitValue(text, section, key string) (string, bool) {
	current := ""
	var value string
	var found bool
	for line := range strings.SplitSeq(strings.TrimPrefix(text, "\ufeff"), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			current = line
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if ok && strings.TrimSpace(k) == key && (current == "" || current == "["+section+"]") {
			value, found = strings.TrimSpace(v), true
		}
	}
	return value, found
}
