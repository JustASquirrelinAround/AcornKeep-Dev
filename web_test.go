package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestAccess(t *testing.T) {
	a := &app{db: database(t), code: random(), attempts: map[string][]time.Time{}}
	cookies := map[string]*http.Cookie{}
	request := func(path, body, csrf string, want int) string {
		t.Helper()
		method := "GET"
		if body != "" {
			method = "POST"
		}
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		for _, c := range cookies {
			r.AddCookie(c)
		}
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("X-CSRF-Token", csrf)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s: got %d, want %d", path, w.Code, want)
		}
		for _, c := range w.Result().Cookies() {
			if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
				t.Fatal("cookie flags")
			}
			cookies[c.Name] = c
		}
		return w.Body.String()
	}
	request("/setup", "", "", 200)
	request("/machine?id=1", "drawing=nas", "", 403)
	csrf := digest("csrf" + cookies["visitor"].Value)
	password := random()
	setup := url.Values{"code": {a.code}, "password": {password}}
	request("/setup", setup.Encode(), "", 403)
	setup.Set("csrf", csrf)
	request("/setup", setup.Encode(), "", 303)
	session := cookies["session"]
	if session == nil || session.MaxAge != 604800 {
		t.Fatal("missing session")
	}
	token := digest("csrf" + session.Value)
	request("/machine?id=1", "drawing=nas", "", 403)
	request("/note?id=1", "{}", "", 403)
	request("/note-done?id=1", "{}", "", 403)
	request("/machine?id=1", "drawing=unknown&csrf="+token, "", 422)
	request("/machine?id=999", "drawing=nas&csrf="+token, "", 404)
	request("/save", `{"Type":"General","Title":"x","Notes":"test","Picture":"unknown"}`, token, 422)
	body := `{"Type":"General","Title":"example","Notes":"<script>alert()</script>","Files":[{"Name":"../file","Contents":"abc\r\n"}]}`
	request("/save", body, "", 403)
	request("/save", body, "wrong", 403)
	if request("/csrf", "", "", 200) != token {
		t.Fatal("wrong session token")
	}
	request("/save", body, token, 200)
	request("/save", `{"Type":"General","Title":"example"}`, token, 422)
	request("/save", `{"Type":"General","ID":1,"Version":9,"Title":"stale","Notes":"x"}`, token, 409)
	for _, u := range []string{"/entry?id=1", "/?q=script", "/edit?id=1"} {
		if strings.Contains(request(u, "", "", 200), "<script>alert") {
			t.Fatal("unescaped HTML")
		}
	}
	if request("/download?id=1&file=0", "", "", 200) != "abc\r\n" {
		t.Fatal("changed file")
	}
	request("/delete?id=1", "version=1&csrf="+token, "", 400)
	for _, page := range []string{request("/entry?id=999", "", "", 404), request("/archive?id=1", "version=5&csrf="+token, "", 409)} {
		if !strings.Contains(page, "Back to entries") || !strings.Contains(page, `<header class="topbar">`) {
			t.Fatal("unstyled error")
		}
	}
	request("/archive?id=1", "version=1&csrf="+token, "", 303)
	if strings.Contains(request("/", "", "", 200), "example") {
		t.Fatal("archive leaked")
	}
	if err := a.password(random(), false); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/", "/?q=example", "/entry?id=1", "/download?id=1&file=0", "/edit?id=1", "/export", "/new"} {
		request(path, "", "", 303)
	}
	delete(cookies, "session")
	for _, path := range []string{"/archive?id=1", "/login"} {
		delete(cookies, "visitor")
		page := request(path, "csrf=expired", "", 403)
		csrf = digest("csrf" + cookies["visitor"].Value)
		if !strings.Contains(page, csrf) || !strings.Contains(page, "Your session expired.") || !strings.Contains(page, "/login") {
			t.Fatal("missing login")
		}
	}
	for range 8 {
		request("/login", "password=bad&csrf="+csrf, "", 200)
	}
	if !strings.Contains(request("/login", "password=bad&csrf="+csrf, "", 200), "Too many") {
		t.Fatal("rate limit")
	}
}

func TestReturnPath(t *testing.T) {
	for _, raw := range []string{"https://example.com/entry", "//example.com", "/%2Fexample.com", "/logout", "/delete", "/save", "/\\example.com", "/entry%0a"} {
		if returnPath(raw) != "/" {
			t.Error(raw)
		}
	}
	if returnPath("/entry?id=1") != "/entry?id=1" {
		t.Fatal("entry not preserved")
	}
}

func TestConcurrentAttempts(t *testing.T) {
	a := app{attempts: map[string][]time.Time{}}
	const addr = "127.0.0.1:1234"
	for range 12 {
		release := a.reserveAttempt(addr)
		if release == nil {
			t.Fatal("successful login counted")
		}
		release()
	}
	admitted := make(chan bool, 25)
	var wg sync.WaitGroup
	for range cap(admitted) {
		wg.Go(func() {
			if a.reserveAttempt(addr) != nil {
				admitted <- true
			}
		})
	}
	wg.Wait()
	if len(admitted) != 8 {
		t.Fatalf("allowed %d guesses", len(admitted))
	}
}

func TestHealth(t *testing.T) {
	a := app{db: database(t)}
	for _, status := range []int{200, 503} {
		for _, method := range []string{"HEAD", "GET"} {
			w := httptest.NewRecorder()
			a.ServeHTTP(w, httptest.NewRequest(method, "/health", nil))
			if w.Code != status || ((method == "HEAD" || status == 503) && w.Body.Len() != 0) {
				t.Fatal(w.Code, w.Body)
			}
		}
		a.db.Close()
	}
}

func TestMachineReturnPath(t *testing.T) {
	path := "/entry?id=1&more=0123456789abcdef.25&more=123456789abcdef0.45&page=1&q=job"
	if returnPath(path) != path {
		t.Fatal("login lost expanded machines")
	}
}
