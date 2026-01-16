package handlers

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func ServeStaticFile(w http.ResponseWriter, r *http.Request, baseDir string, fileServer http.Handler) {
    if strings.HasPrefix(r.URL.Path, "/api/") {
        http.NotFound(w, r)
        return
    }

    path := strings.TrimPrefix(r.URL.Path, "/catalog/")
    fullPath := filepath.Join(baseDir, path)

    _, err := os.Stat(fullPath)
    if err != nil {
        http.NotFound(w, r) 
        return
    }

    fileServer.ServeHTTP(w, r)
}
