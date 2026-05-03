package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/rubenalejandrocalderoncorona/aicilhub/internal/api"
	"github.com/rubenalejandrocalderoncorona/aicilhub/internal/session"
)

func main() {
	port := os.Getenv("AICILHUB_PORT")
	if port == "" {
		port = "8766"
	}

	// Static web UI: look next to the binary, then fall back to env var.
	staticDir := os.Getenv("AICILHUB_STATIC")
	if staticDir == "" {
		exe, err := os.Executable()
		if err == nil {
			candidate := filepath.Join(filepath.Dir(exe), "..", "Resources", "web-static")
			if _, err := os.Stat(candidate); err == nil {
				staticDir = candidate
			}
		}
	}

	mgr := session.New()
	mux := api.BuildMux(mgr, staticDir)

	if staticDir != "" {
		log.Printf("serving static UI from %s", staticDir)
	}
	log.Printf("aicilhub server running at http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
