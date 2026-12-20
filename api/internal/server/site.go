package server

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// siteHandler serves the exported website (web/out) so the site and the API
// share one address. Pages with an ID in the address (/u/ID, /vs/X/Y, /c/RUN,
// /m/MATCH) are answered with one page each, which reads the ID in the browser.
func siteHandler(dir string) http.Handler {
	if dir == "" {
		return http.NotFoundHandler()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := path.Clean("/" + r.URL.Path)
		var file string
		switch {
		case p == "/":
			file = "index.html"
		case strings.HasPrefix(p, "/u/"):
			file = "u.html"
		case strings.HasPrefix(p, "/vs/"):
			file = "vs.html"
		case strings.HasPrefix(p, "/c/"):
			file = "c.html"
		case strings.HasPrefix(p, "/m/"):
			file = "m.html"
		case strings.HasPrefix(p, "/p/"):
			file = "p.html"
		default:
			file = strings.TrimPrefix(p, "/")
		}
		if served(w, r, dir, file) || served(w, r, dir, file+".html") || served(w, r, dir, path.Join(file, "index.html")) {
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		if b, err := os.ReadFile(filepath.Join(dir, "404.html")); err == nil {
			w.Write(b)
		}
	})
}

func served(w http.ResponseWriter, r *http.Request, dir, rel string) bool {
	full := filepath.Join(dir, filepath.FromSlash(rel))
	// path.Clean above keeps rel inside dir; double-check anyway.
	if !strings.HasPrefix(full, filepath.Clean(dir)+string(os.PathSeparator)) {
		return false
	}
	st, err := os.Stat(full)
	if err != nil || st.IsDir() {
		return false
	}
	if strings.HasPrefix(rel, "_next/static/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=300")
	}
	http.ServeFile(w, r, full)
	return true
}
