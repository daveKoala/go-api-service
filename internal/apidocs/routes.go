package apidocs

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed static/swagger.json static/swagger.yaml static/index.html
var docsFS embed.FS

func RegisterRoutes(mux *http.ServeMux) {
	sub, err := fs.Sub(docsFS, "static")
	if err != nil {
		// If embedded files are missing/corrupt, fail closed for docs endpoints.
		return
	}

	fileServer := http.FileServer(http.FS(sub))
	mux.Handle("GET /docs/", http.StripPrefix("/docs/", fileServer))
	mux.HandleFunc("GET /docs", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/docs/", http.StatusMovedPermanently)
	})
}
