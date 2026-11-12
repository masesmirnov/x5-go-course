package usersapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type createUserRequest struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type errorBody struct {
	Error string `json:"error"`
}

func NewHandler(store *Store) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, recovery, logging)

	r.Get("/health", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Route("/users", func(r chi.Router) {
		r.Post("/", createUser(store))
		r.Get("/{id}", getUser(store))
	})
	return r
}

func createUser(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in createUserRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			slog.Warn("invalid json", "request_id", middleware.GetReqID(r.Context()), "err", err)
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}
		if err := validateUser(in.Name, in.Age); err != nil {
			slog.Warn("invalid user", "request_id", middleware.GetReqID(r.Context()), "err", err)
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, store.Create(in.Name, in.Age))
	}
}

func getUser(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := store.Get(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, u)
	}
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		slog.Info("request",
			"request_id", middleware.GetReqID(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				slog.Error("panic recovered", "request_id", middleware.GetReqID(r.Context()), "err", p)
				writeError(w, http.StatusInternalServerError, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, errorBody{Error: msg})
}
