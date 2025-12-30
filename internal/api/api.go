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
		resourceFunc(w, r, cfg, storage, r.PathValue("id"), uint(0))
	})

	r.HandleFunc("GET /res/{id}/{index}", func(w http.ResponseWriter, r *http.Request) {
		indexStr := r.PathValue("index")
		index, err := strconv.ParseUint(indexStr, 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid index number")
			return
		}

		resourceFunc(w, r, cfg, storage, r.PathValue("id"), uint(index))
	})

	return r
}

func resourceFunc(w http.ResponseWriter, r *http.Request, cfg *config.Cfg, storage *storage.Storage, postID string, index uint) {
	if cfg.ImagesFS == nil {
		writeErr(w, http.StatusForbidden, "this server does not serve resources")
		return
	}

	path, ok := storage.FetchResourcePath(postID, uint(index))
	if !ok {
		writeErr(w, http.StatusNotFound, "resource not found")
		return
	}

	http.ServeFileFS(w, r, cfg.ImagesFS, path)
}

func writeErr(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}
