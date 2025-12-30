package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/dragsbruh/serber/internal/config"
	"github.com/dragsbruh/serber/internal/storage"
)

func Router(cfg *config.Cfg, storage *storage.Storage) http.Handler {
	r := http.NewServeMux()

	apiRouter := ApiRouter(cfg, storage)

	r.Handle("/api/v1/", http.StripPrefix("/api/v1", apiRouter))

	return r
}

func ApiRouter(cfg *config.Cfg, storage *storage.Storage) http.Handler {
	r := http.NewServeMux()

	r.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(storage.FetchCategories())
	})

	r.HandleFunc("GET /c/{category}", func(w http.ResponseWriter, r *http.Request) {
		nStr := r.URL.Query().Get("n")
		n := cfg.DefaultCount

		if nStr != "" {
			var err error
			n, err = strconv.ParseUint(nStr, 10, 64)
			if err != nil || n == 0 {
				writeErr(w, http.StatusBadRequest, "invalid count `n`")
				return
			}
		}

		if n > cfg.MaxCount {
			n = cfg.MaxCount
		}

		items := storage.FetchCategory(r.PathValue("category"), n)
		if items == nil {
			writeErr(w, http.StatusNotFound, "category not found")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(items)
	})

	r.HandleFunc("GET /res/{id}", func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")

		path, ok := storage.FetchResourcePath(idStr, 0)
		if !ok {
			writeErr(w, http.StatusNotFound, "resource not found")
			return
		}

		http.ServeFileFS(w, r, cfg.ImagesFS, path)
	})

	r.HandleFunc("GET /res/{id}/{index}", func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		indexStr := r.PathValue("index")

		index, err := strconv.ParseUint(indexStr, 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid index number")
			return
		}

		path, ok := storage.FetchResourcePath(idStr, uint(index))
		if !ok {
			writeErr(w, http.StatusNotFound, "resource not found")
			return
		}

		http.ServeFileFS(w, r, cfg.ImagesFS, path)
	})

	return r
}

func writeErr(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}
