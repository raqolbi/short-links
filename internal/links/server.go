package links

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
)

// Handler answers two questions: "make this one short" and "where does this one go?"
func Handler(store *Store) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /links", func(w http.ResponseWriter, r *http.Request) {
		var ask struct {
			Target string `json:"target"`
			Shop   int    `json:"shop"`
		}
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&ask)
		if err != nil || !strings.HasPrefix(ask.Target, "https://") {
			http.Error(w, "send a target that begins with https://, and the number of the shop", http.StatusBadRequest)
			return
		}
		code, err := store.Add(r.Context(), ask.Target, ask.Shop)
		if err != nil {
			fail(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"code": code})
	})

	mux.HandleFunc("GET /{code}", func(w http.ResponseWriter, r *http.Request) {
		target, err := store.Find(r.Context(), r.PathValue("code"))
		switch {
		case errors.Is(err, ErrUnknown):
			http.NotFound(w, r)
		case err != nil:
			fail(w, r, err)
		default:
			http.Redirect(w, r, target, http.StatusFound)
		}
	})

	return mux
}

// fail writes down what went wrong, and tells the visitor only that something did.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	if r.Context().Err() != nil {
		return // the visitor has left
	}
	slog.Error("request failed", "path", r.URL.Path, "error", err)
	http.Error(w, "something went wrong", http.StatusInternalServerError)
}
