package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestScanInbox(t *testing.T) {
	t.Setenv("ACORNKEEP_HTTPS", "")
	a := &app{db: database(t)}
	if err := a.password(random(), true); err != nil {
		t.Fatal(err)
	}
	owner, other := random(), random()
	for _, token := range []string{owner, other} {
		if _, err := a.db.Exec("INSERT INTO sessions VALUES(?,1,unixepoch()+600)", digest(token)); err != nil {
			t.Fatal(err)
		}
	}
	var link struct{ Key, ID string }
	peer := "192.168.1.42:4783"
	call := func(scheme, action, token, body string, want int) string {
		t.Helper()
		req := httptest.NewRequest("POST", scheme+"://keep.example/scan/"+action, strings.NewReader(body))
		req.RemoteAddr = peer
		req.Header.Set("X-Forwarded-For", "127.0.0.1")
		if action == "receive" {
			req.Header.Set("Authorization", "Bearer "+token)
		} else {
			req.AddCookie(&http.Cookie{Name: "session", Value: token})
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		w := httptest.NewRecorder()
		a.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s got %d want %d", action, w.Code, want)
		}
		return w.Body.String()
	}
	form := func(token string) string {
		return url.Values{"csrf": {digest("csrf" + token)}, "id": {link.ID}}.Encode()
	}
	start := func() {
		data := call("https", "start", owner, form(owner), 200)
		if json.Unmarshal([]byte(data), &link) != nil || len(link.Key) != 48 || link.ID == "" {
			t.Fatal("invalid scan key")
		}
	}
	call("https", "start", owner, "", 403)
	call("http", "start", owner, form(owner), 403)
	start()
	report := "{\"format\":\"acornkeep.scan\",\"version\":1,\"machine\":{\"hostname\":\"example\",\"platform\":\"Linux\"},\"files\":[{\"id\":\"1\",\"path\":\"example.sh\",\"contents\":\"# test\"}]}"
	call("https", "poll", owner, form(owner), 204)
	call("https", "poll", other, form(other), 410)
	call("https", "cancel", other, form(other), 410)
	call("http", "receive", link.Key, report, 403)
	call("https", "receive", random(), report, 410)
	call("https", "receive", link.Key, strings.Repeat("x", 8<<20+1), 413)
	for _, invalid := range []string{"{}", strings.Replace(report, "Linux", "Other", 1), strings.Replace(report, "# test", strings.Repeat("x", 1<<20+1), 1)} {
		call("https", "receive", link.Key, invalid, 400)
	}
	call("https", "receive", link.Key, report, 201)
	call("https", "receive", link.Key, report, 410)
	if got := call("https", "poll", owner, form(owner), 200); got != report {
		t.Fatal("report changed")
	}
	call("https", "cancel", owner, form(owner), 204)
	call("https", "poll", owner, form(owner), 410)
	start()
	call("https", "cancel", owner, form(owner), 204)
	call("https", "receive", link.Key, report, 410)
	start()
	a.scans.jobs[link.ID].expires = time.Now().Add(-time.Second)
	call("https", "receive", link.Key, report, 410)
	optIn := form(owner) + "&allowHTTP=yes"
	peer = "203.0.113.15:5000"
	call("http", "start", owner, optIn, 403)
	peer = "[fd01::2]:8043"
	data := call("http", "start", owner, optIn, 200)
	if json.Unmarshal([]byte(data), &link) != nil {
		t.Fatal("missing local link")
	}
	call("https", "receive", link.Key, report, 403)
	peer = "198.51.100.2:8034"
	call("http", "receive", link.Key, report, 403)
	peer = "10.0.0.4:3100"
	call("http", "receive", link.Key, report, 201)
	call("http", "receive", link.Key, report, 410)
	call("http", "poll", other, form(other), 410)
	call("https", "poll", owner, form(owner), 410)
	if got := call("http", "poll", owner, form(owner), 200); got != report {
		t.Fatal("report changed")
	}
	call("http", "cancel", owner, form(owner), 204)
	start()
	if _, err := a.db.Exec("DELETE FROM sessions"); err != nil {
		t.Fatal(err)
	}
	call("https", "receive", link.Key, report, 403)
}

func TestScanGroupValidation(t *testing.T) {
	raw, err := os.ReadFile("docs/import/example.json")
	if err != nil || !validScan(raw) {
		t.Fatal("expected a valid grouped report", err)
	}
	var r scanReport
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	check := func(want bool) {
		t.Helper()
		b, err := json.Marshal(r)
		if err != nil || validScan(b) != want {
			t.Fatal("unexpected group validation", err)
		}
	}
	r.Suggestions[1].Files = append(r.Suggestions[1].Files, "photos")
	check(true)
	r.Suggestions[1].Files[2] = "disk"
	check(false)
	r.Suggestions[1].Files[2] = "missing"
	check(false)
	r.Suggestions[1].Files = []string{"disk"}
	check(false)
	r.Suggestions = nil
	check(true)
	r.Files[1].Path = r.Files[0].Path
	check(false)
}
