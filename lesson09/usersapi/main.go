// Заготовка практики урока 9: один эндпоинт без контракта.
//
// Задача — превратить «просто работающий эндпоинт» в задокументированный API:
//  1. добавить swaggo-аннотации к GET /api/v1/status;
//  2. сгенерировать спецификацию:  swag init -g main.go --output ./docs
//     и раскомментировать импорт docs ниже;
//  3. подключить Swagger UI на /swagger/* и открыть /swagger/index.html;
//  4. (по времени) добавить POST /api/v1/users с аннотациями.
package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "lesson09-practice-stub/docs"
)

func main() {
	if err := http.ListenAndServe(":8080", newRouter()); err != nil {
		os.Exit(1)
	}
}

func newRouter() http.Handler {
	api := &API{store: NewStore()}

	r := chi.NewRouter()

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/status", status)
		r.Post("/users", api.createUser)
		r.Get("/tasks", api.listTasks)
		r.Post("/tasks", api.createTask)
		r.Get("/tasks/{id}", api.getTask)
		r.Put("/tasks/{id}", api.updateTask)
		r.Delete("/tasks/{id}", api.deleteTask)
	})

	return r
}

// @title		Users API
// @version	1.0
// @BasePath	/api/v1

// status godoc
//
//	@Summary	Статус сервиса
//	@Tags		status
//	@Produce	json
//	@Success	200	{object}	map[string]string	"сервис работает"
//	@Router		/status [get]
func status(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

type API struct {
	store *Store
}

type ErrorResponse struct {
	Error string `json:"error" example:"title required"`
	Code  string `json:"code" example:"VALIDATION_ERROR"`
}

func respondError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, ErrorResponse{Error: message, Code: code})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func queryInt(r *http.Request, name string, def int) int {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return -1
	}
	return n
}
