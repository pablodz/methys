package web

import (
	"embed"
	"net/http"
	"strings"
)

//go:embed templates/*
var templateFS embed.FS

func ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	switch {
	case path == "/" || strings.HasPrefix(path, "/chat/"):
		data, _ := templateFS.ReadFile("templates/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
	case path == "/connectors":
		data, _ := templateFS.ReadFile("templates/connectors.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
	default:
		http.NotFound(w, r)
	}
}

func Handler() http.Handler {
	return http.HandlerFunc(ServeHTTP)
}
