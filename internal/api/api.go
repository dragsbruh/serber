package api

import (
	"encoding/json"
	"net/http"
	"path"
	"strconv"

	"github.com/dragsbruh/serber/internal/config"
	"github.com/dragsbruh/serber/internal/storage"
)

func Router(cfg *config.Cfg, storage *storage.Storage) http.Handler {
	r := http.NewServeMux()

	if cfg.RedirectURL != "no" {
		r.Handle("/", http.RedirectHandler(cfg.RedirectURL, http.StatusFound))
	}

	r.Handle(cfg.ApiPrefix, http.StripPrefix(path.Clean(cfg.ApiPrefix), ApiRouter(cfg, storage)))

	return r
}

func ApiRouter(cfg *config.Cfg, storage *storage.Storage) http.Handler {
	r := http.NewServeMux()

	r.HandleFunc("/get/{category}", func(w http.ResponseWriter, r *http.Request) {
		nStr := r.URL.Query().Get("n")
		n := cfg.DefaultCount

		if nStr != "" {
			var err error
			n, err = strconv.ParseUint(nStr, 10, 64)
			if err != nil {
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

	r.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(storage.Categories())
	})

	r.HandleFunc("/file/{path...}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, cfg.ImagesFS, r.PathValue("path"))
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
