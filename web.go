package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func dashboard(api http.Handler) http.Handler {
	root := os.Getenv("WEB_DIR")
	if root == "" {
		root = "../web"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" || strings.HasPrefix(r.URL.Path, "/api/") {
			api.ServeHTTP(w, r)
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}
		if strings.ContainsAny(name, "/\\") || strings.HasPrefix(name, ".") {
			http.NotFound(w, r)
			return
		}
		switch filepath.Ext(name) {
		case ".html", ".css", ".mjs", ".js", ".png":
			http.ServeFile(w, r, filepath.Join(root, name))
		default:
			http.NotFound(w, r)
		}
	})
}
