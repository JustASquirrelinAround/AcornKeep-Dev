package main

import (
	"path/filepath"
	"strings"
)

func scriptName(path string) bool {
	switch filepath.Ext(path) {
	case ".sh", ".bash", ".zsh", ".ksh", ".py", ".rb", ".pl", ".php", ".ps1", ".lua", ".js", ".mjs":
		return true
	}
	return false
}

// Read only a literal executable or the first literal script argument of
// a known interpreter. Never expand shell syntax, options, variables or PATH.
func scriptPath(command string) string {
	command = strings.TrimSpace(command)
	if strings.ContainsAny(command, "\x00\r\n`$%;&|<>\\*?[](){}") {
		return ""
	}
	word := func() string {
		if command == "" {
			return ""
		}
		if command[0] == '\'' || command[0] == '"' {
			quote := command[0]
			name, tail, ok := strings.Cut(command[1:], string(quote))
			if !ok || tail != "" && tail[0] != ' ' && tail[0] != '\t' {
				return ""
			}
			command = strings.TrimSpace(tail)
			return name
		}
		n := strings.IndexAny(command, " \t")
		if n < 0 {
			n = len(command)
		}
		name := command[:n]
		command = strings.TrimSpace(command[n:])
		if strings.ContainsAny(name, "'\"") {
			return ""
		}
		return name
	}
	path := word()
	switch filepath.Base(path) {
	case "env", "sudo", "su", "doas", "nice", "timeout", "nohup", "run-parts", "xargs", "flock":
		return ""
	case "sh", "bash", "zsh", "ksh", "dash", "python", "python3", "perl", "ruby", "php", "pwsh", "lua", "node":
		path = word()
	}
	if !filepath.IsAbs(path) || path == "/" || filepath.Clean(path) != path {
		return ""
	}
	return path
}

func (s *linuxScanner) references(path, id, text string) {
	unit := strings.Contains(path, "/systemd/")
	system := path == "/etc/crontab" || strings.HasPrefix(path, "/etc/cron.d/")
	if !unit && !system && !strings.HasPrefix(path, "/var/spool/cron/") && !strings.HasPrefix(path, "crontab:") {
		return
	}
	for line := range strings.SplitSeq(strings.TrimPrefix(text, "\ufeff"), "\n") {
		if s.err != nil {
			return
		}
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		command := ""
		if unit {
			key, value, ok := strings.Cut(line, "=")
			if !ok || strings.TrimSpace(value) == "" {
				continue
			}
			switch strings.TrimSpace(key) {
			case "ExecStart", "ExecStartPre", "ExecStartPost", "ExecStop", "ExecStopPost", "ExecReload", "ExecCondition":
				command = strings.TrimLeft(strings.TrimSpace(value), "-+:!")
			default:
				continue
			}
		} else {
			first := strings.Fields(line)[0]
			if strings.Contains(first, "=") || strings.HasPrefix(strings.TrimSpace(line[len(first):]), "=") {
				continue
			}
			columns := 5
			if strings.HasPrefix(line, "@") {
				columns = 1
			}
			if system {
				columns++
			}
			command = line
			for range columns {
				n := strings.IndexAny(command, " \t")
				if n < 0 {
					command = ""
					break
				}
				command = strings.TrimSpace(command[n:])
			}
		}
		target := scriptPath(command)
		if target == "" {
			s.issue(path, "unclear", id)
			continue
		}
		s.capture(target, "Script", id, false)
		s.referencesByID[id] = append(s.referencesByID[id], target)
	}
}
