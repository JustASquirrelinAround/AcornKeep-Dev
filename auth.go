package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

func random() string         { var b [24]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func (a *app) hash() ([]byte, error) {
	var b []byte
	err := a.db.QueryRow("SELECT password FROM owner").Scan(&b)
	return b, err
}

func (a *app) password(p string, setup bool) error {
	if utf8.RuneCountInString(p) < 10 || len(p) > 72 {
		return errors.New("Use at least 10 characters and at most 72 bytes.")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if setup {
		_, err = tx.Exec("INSERT INTO owner VALUES(1,?)", hash)
	} else {
		err = changed(tx.Exec("UPDATE owner SET password=? WHERE id=1", hash))
	}
	if err != nil {
		return errors.New("Check that setup is complete and try again.")
	}
	if _, err = tx.Exec("DELETE FROM sessions"); err != nil {
		return err
	}
	return tx.Commit()
}

// Reserve a slot before checking a password. Only failed guesses retain it.
func (a *app) reserveAttempt(addr string) func() {
	host, _, _ := net.SplitHostPort(addr)
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	for ip, times := range a.attempts {
		for len(times) > 0 && now.Sub(times[0]) > time.Minute {
			times = times[1:]
		}
		if len(times) == 0 {
			delete(a.attempts, ip)
		} else {
			a.attempts[ip] = times
		}
	}
	if len(a.attempts[host]) >= 8 {
		return nil
	}
	a.attempts[host] = append(a.attempts[host], now)
	return func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		times := a.attempts[host]
		for i, t := range times {
			if t == now {
				a.attempts[host] = append(times[:i], times[i+1:]...)
				break
			}
		}
	}
}

func cookie(w http.ResponseWriter, r *http.Request, name, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", MaxAge: age, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil || os.Getenv("ACORNKEEP_HTTPS") == "1"})
}

func value(r *http.Request, key string) string {
	c, err := r.Cookie(key)
	if err != nil {
		return ""
	}
	return c.Value
}

func failure(w http.ResponseWriter) {
	http.Error(w, "AcornKeep could not access your data. Check disk space and permissions.", 500)
}

func (a *app) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "same-origin")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'; object-src 'none'")
	path := r.URL.Path
	if path == "/health" && (r.Method == "GET" || r.Method == "HEAD") {
		var ready int
		if err := a.db.QueryRowContext(r.Context(), "SELECT EXISTS(SELECT 1 FROM owner)").Scan(&ready); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
		} else if r.Method == "GET" {
			fmt.Fprintln(w, "ok")
		}
		return
	}
	if r.Method != "GET" && r.Method != "POST" {
		http.Error(w, "Method unavailable.", 405)
		return
	}
	if path == "/favicon.ico" || path == "/favicon.svg" {
		w.Header().Set("Content-Type", "image/svg+xml")
		icon, _ := fs.ReadFile(assets, "favicon.svg")
		w.Write(icon)
		return
	}
	if path == "/next.woff2" || path == "/mono.woff2" {
		w.Header().Set("Content-Type", "font/woff2")
		http.FileServer(http.FS(assets)).ServeHTTP(w, r)
		return
	}
	if path == "/art.svg" || path == "/editor.js" || path == "/app.css" || path == "/app.js" || path == "/theme.js" {
		http.FileServer(http.FS(assets)).ServeHTTP(w, r)
		return
	}
	if path == "/scan/receive" && r.Method == "POST" {
		a.receiveScan(w, r)
		return
	}
	token := value(r, "session")
	var active bool
	if token != "" {
		err := a.db.QueryRow("SELECT EXISTS(SELECT 1 FROM sessions WHERE token=? AND expires>unixepoch())", digest(token)).Scan(&active)
		if err != nil {
			failure(w)
			return
		}
	}
	if !active {
		token = value(r, "visitor")
		if token == "" {
			token = random()
			cookie(w, r, "visitor", token, 3600)
		}
	}
	p := Page{CSRF: digest("csrf" + token), Signed: active}
	if r.Method == "POST" {
		r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
		csrf := r.Header.Get("X-CSRF-Token")
		jsonRequest := path == "/save" || path == "/scan/import" || path == "/note" || path == "/note-done"
		if !jsonRequest {
			if r.ParseForm() != nil {
				http.Error(w, "Check the form size.", 400)
				return
			}
			csrf = r.PostForm.Get("csrf")
		}
		if !active && path != "/setup" && (path != "/login" || subtle.ConstantTimeCompare([]byte(csrf), []byte(p.CSRF)) != 1) {
			if jsonRequest {
				http.Error(w, "Session expired.", 403)
				return
			}
			p.Mode = "login"
			p.Expired = true
			p.Error = "Your session expired. Sign in and try again."
			renderStatus(w, p, http.StatusForbidden)
			return
		}
		if subtle.ConstantTimeCompare([]byte(csrf), []byte(p.CSRF)) != 1 {
			http.Error(w, "Session expired. Sign in again in another tab before reloading.", 403)
			return
		}
	}
	if !active {
		a.signIn(w, r, p)

		return
	}
	if path == "/csrf" && r.Method == "GET" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprint(w, p.CSRF)
		return
	}
	if path == "/logout" && r.Method == "POST" {
		a.scans.logout(digest(token))
		if _, err := a.db.Exec("DELETE FROM sessions WHERE token=?", digest(token)); err != nil {
			failure(w)
			return
		}
		cookie(w, r, "session", "", -1)
		http.Redirect(w, r, "/login", 303)
		return
	}
	if r.Method == "POST" && (path == "/scan/start" || path == "/scan/poll" || path == "/scan/cancel") {
		a.scanAction(w, r, digest(token))
		return
	}
	if r.Method == "POST" && (path == "/scan/review" || path == "/scan/paths" || path == "/scan/discard" || path == "/scan/import") {
		a.reviewAction(w, r, digest(token))
		return
	}
	if path == "/secrets.js" || path == "/scan.js" || path == "/scan.css" {
		http.FileServer(http.FS(assets)).ServeHTTP(w, r)
		return
	}
	a.entries(w, r, p)
}

// Build redirects from known read routes. Never forward a supplied host or scheme.
func returnPath(raw string) string {
	u, err := url.ParseRequestURI(raw)
	if err != nil || u.IsAbs() || u.Host != "" {
		return "/"
	}
	switch u.Path {
	case "/", "/scan", "/entry", "/new", "/edit", "/duplicate", "/download":
		return (&url.URL{Path: u.Path, RawQuery: u.Query().Encode()}).RequestURI()
	}
	return "/"
}

func (a *app) signIn(w http.ResponseWriter, r *http.Request, p Page) {
	path := r.URL.Path
	hash, err := a.hash()
	setup := errors.Is(err, sql.ErrNoRows)
	if err != nil && !setup {
		failure(w)
		return
	}
	target := "/login"
	if setup {
		target = "/setup"
	}
	if path != target {
		if !setup && r.Method == "GET" {
			if next := returnPath(r.URL.RequestURI()); next != "/" {
				target += "?next=" + url.QueryEscape(next)
			}
		}
		http.Redirect(w, r, target, 303)
		return
	}
	p.Mode = target[1:]
	if r.Method == "POST" {
		pass := r.PostForm.Get("password")
		release := a.reserveAttempt(r.RemoteAddr)
		switch {
		case release == nil:
			p.Error = "Too many attempts. Wait a minute and try again."
		case setup:
			if a.code == "" || r.PostForm.Get("code") != a.code {
				p.Error = "Check the setup code in the current server log."
			} else if err = a.password(pass, true); err != nil {
				p.Error = err.Error()
			} else {
				hash, err = a.hash()
				if err != nil {
					failure(w)
					return
				}
			}
		case len(pass) > 72 || bcrypt.CompareHashAndPassword(hash, []byte(pass)) != nil:
			p.Error = "Check your password and try again."
		}
		if p.Error == "" {
			release()
			session := random()
			const week = 7 * 86400
			a.db.Exec("DELETE FROM sessions WHERE expires<=unixepoch()")
			if changed(a.db.Exec("INSERT INTO sessions SELECT ?,id,unixepoch()+? FROM owner WHERE password=?", digest(session), week, hash)) != nil {
				failure(w)
				return
			}
			cookie(w, r, "session", session, week)
			http.Redirect(w, r, returnPath(r.URL.Query().Get("next")), 303)
			return
		}
	}
	render(w, p)
}
