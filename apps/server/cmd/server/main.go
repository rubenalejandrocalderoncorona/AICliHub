package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/rubenalejandrocalderoncorona/aicilhub/internal/api"
	"github.com/rubenalejandrocalderoncorona/aicilhub/internal/session"
)

func main() {
	port := os.Getenv("AICILHUB_PORT")
	if port == "" {
		port = "8766"
	}

	mgr := session.New()
	mux := api.BuildMux(mgr)

	log.Printf("aicilhub server running at http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
