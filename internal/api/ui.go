package api

import (
	"embed"
	"io/fs"
	"net/http"
)

// uiFS holds the React build from web/ (npm run build). The directory always
// contains a tracked .gitkeep so the package compiles before the first build.
//
//go:embed all:ui/dist
var uiFS embed.FS

// contentPolicy is the CSP of every HTML document the server returns.
const contentPolicy = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data: blob:; worker-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'"

// mountUI serves the product UI under /ui/. Assets are content-hashed by the
// build; index.html is never cached so a new build is picked up at reload.
func (s *Server) mountUI(mux *http.ServeMux) {
	dist := mustSub(uiFS, "ui/dist")
	mux.HandleFunc("GET /ui/{$}", func(w http.ResponseWriter, r *http.Request) {
		b, err := fs.ReadFile(dist, "index.html")
		if err != nil {
			http.Error(w, "UI not built: run npm ci && npm run build in web/", http.StatusServiceUnavailable)
			return
		}
		h := w.Header()
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Content-Security-Policy", contentPolicy)
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		w.Write(b)
	})
	assets := http.StripPrefix("/ui/", http.FileServerFS(dist))
	mux.Handle("GET /ui/assets/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		assets.ServeHTTP(w, r)
	}))
	// PDF.js data files (character maps, standard fonts, decoder fallbacks).
	mux.Handle("GET /ui/pdfjs/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-cache")
		assets.ServeHTTP(w, r)
	}))
}
