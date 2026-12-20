package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSiteHandler(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(full), 0o755)
		os.WriteFile(full, []byte(body), 0o644)
	}
	write("index.html", "home")
	write("u.html", "uni")
	write("vs.html", "rivalry")
	write("play.html", "sim")
	write("404.html", "missing")
	write("_next/static/app.js", "js")
	write("ink/heart.svg", "<svg/>")
	h := siteHandler(dir)

	cases := []struct {
		path, body string
		code       int
	}{
		{"/", "home", 200},
		{"/play", "sim", 200},
		{"/u/unilag", "uni", 200},
		{"/vs/ui/unilag", "rivalry", 200},
		{"/ink/heart.svg", "<svg/>", 200},
		{"/_next/static/app.js", "js", 200},
		{"/nope", "missing", 404},
		{"/../secret", "missing", 404},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, c.path, nil))
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.body) {
			t.Errorf("%s: got %d %q, want %d %q", c.path, rec.Code, rec.Body.String(), c.code, c.body)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/_next/static/app.js", nil))
	if !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Error("static assets should be cached long-term")
	}
}
