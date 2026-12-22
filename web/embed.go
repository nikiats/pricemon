package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed static
var files embed.FS

// Page создает обработчик встроенной HTML-страницы с указанным именем.
func Page(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, files, path.Join("static/pages", name))
	}
}

// Assets создает обработчик встроенных статических файлов из указанного каталога.
// Prefix удаляется из адреса запроса перед поиском файла.
func Assets(prefix, directory string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, prefix)
		if !fs.ValidPath(name) {
			http.NotFound(w, r)
			return
		}

		http.ServeFileFS(w, r, files, path.Join("static", directory, name))
	}
}
