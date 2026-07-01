package main

import (
	"embed"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

//go:embed static
var staticFiles embed.FS

const (
	defaultPort = "4097"
	kubeconfig  = "/root/.kube/config"
)

func main() {
	port := os.Getenv("KUBECONFIG_UI_PORT")
	if port == "" {
		port = defaultPort
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		data, err := staticFiles.ReadFile("static/index.html")
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
	})

	mux.HandleFunc("POST /api/kubeconfig", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "failed to read body", http.StatusBadRequest)
			return
		}
		if len(body) == 0 {
			http.Error(w, "empty body", http.StatusBadRequest)
			return
		}

		if err := os.MkdirAll(filepath.Dir(kubeconfig), 0755); err != nil {
			http.Error(w, "failed to create directory: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if err := os.WriteFile(kubeconfig, body, 0600); err != nil {
			http.Error(w, "failed to write: "+err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "kubeconfig written (%d bytes)", len(body))
	})

	addr := "0.0.0.0:" + port
	fmt.Fprintf(os.Stderr, "[kubeconfig-ui] Listening on %s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		fmt.Fprintf(os.Stderr, "[kubeconfig-ui] error: %v\n", err)
		os.Exit(1)
	}
}
