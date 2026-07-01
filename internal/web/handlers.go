package web

import (
	"embed"
	"net/http"
	"strings"
)

//go:embed templates/*
var templateFS embed.FS

func ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" || strings.HasPrefix(r.URL.Path, "/chat/") {
		data, _ := templateFS.ReadFile("templates/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
		return
	}
	http.NotFound(w, r)
}

func Handler() http.Handler {
	return http.HandlerFunc(ServeHTTP)
}
