//go:build prod
// +build prod

package main

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed frontend/dist/*
var frontendFiles embed.FS

func init() {
	// Serve embedded frontend files in production
	frontendFS, err := fs.Sub(frontendFiles, "frontend/dist")
	if err != nil {
		panic(err)
	}

	fileServer := http.FileServer(http.FS(frontendFS))

	// Serve static files with SPA routing support
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Don't interfere with API routes
		if strings.HasPrefix(r.URL.Path, "/api") {
			return
		}

		// Try to serve the requested file
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}

		// Check if file exists
		_, err := frontendFS.Open(path)
		if err != nil {
			// File not found, serve index.html for SPA routing
			r.URL.Path = "/index.html"
		}

		// Serve the file
		fileServer.ServeHTTP(w, r)
	})
}

