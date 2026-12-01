// Стартовый код практики урока 14: API на chi из прошлых занятий.
//
// ЗАДАЧА: заменить in-memory хранилище (map ниже) на PostgreSQL:
//  1. написать goose-миграцию users (см. requirements в ../README.md);
//  2. подключиться через sqlx/pgx с настройками пула и Ping;
//  3. переписать методы store на INSERT / SELECT / SELECT by id;
//  4. создание пользователя — в транзакции с проверкой дубля email.
//
// Внешний контракт (JSON и коды ответов) менять не нужно —
// снаружи API должно остаться точно таким же.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "usersapi/docs"
)

type User struct {
	ID        int64     `db:"id" json:"id" example:"1"`
	Email     string    `db:"email" json:"email" example:"alice@campus.local"`
	Name      string    `db:"name" json:"name" example:"Alice"`
	Status    string    `db:"status" json:"status" example:"active"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type createUserRequest struct {
	Email string `json:"email" example:"alice@campus.local"`
	Name  string `json:"name" example:"Alice"`
}

type errorResponse struct {
	Error string `json:"error" example:"user not found"`
}

var (
	errNotFound   = errors.New("user not found")
	errEmailTaken = errors.New("email already taken")
)

type store struct {
	db *sqlx.DB
}

func newStore(db *sqlx.DB) *store {
	return &store{db: db}
}

func (s *store) create(ctx context.Context, email, name string) (User, error) {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var exists bool
	if err := tx.GetContext(ctx, &exists,
		`SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`, email); err != nil {
		return User{}, err
	}
	if exists {
		return User{}, errEmailTaken
	}

	var u User
	err = tx.GetContext(ctx, &u,
		`INSERT INTO users (email, name) VALUES ($1, $2)
		 RETURNING id, email, name, status, created_at`, email, name)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return User{}, errEmailTaken
	}
	if err != nil {
		return User{}, err
	}
	return u, tx.Commit()
}

func (s *store) get(ctx context.Context, id int64) (User, error) {
	var u User
	err := s.db.GetContext(ctx, &u,
		`SELECT id, email, name, status, created_at FROM users WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, errNotFound
	}
	return u, err
}

func (s *store) list(ctx context.Context, limit int) ([]User, error) {
	users := []User{}
	err := s.db.SelectContext(ctx, &users,
		`SELECT id, email, name, status, created_at FROM users ORDER BY id LIMIT $1`, limit)
	return users, err
}

func openDB(ctx context.Context, dsn string) (*sqlx.DB, error) {
	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func dsn() string {
	if v := os.Getenv("DATABASE_URL"); v != "" {
		return v
	}
	return "postgres://postgres:postgres@localhost:5432/lesson14?sslmode=disable"
}

// @title		Users API
// @version	1.0
// @BasePath	/
func main() {
	db, err := openDB(context.Background(), dsn())
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer func() { _ = db.Close() }()

	log.Println("api listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", newRouter(newStore(db))))
}

type API struct {
	st *store
}

func newRouter(st *store) http.Handler {
	api := &API{st: st}

	r := chi.NewRouter()
	r.Get("/swagger/*", httpSwagger.WrapHandler)
	r.Post("/users", api.createUser)
	r.Get("/users", api.listUsers)
	r.Get("/users/{id}", api.getUser)
	r.Post("/tasks", api.createTask)
	r.Get("/tasks", api.listTasks)
	r.Get("/tasks/{id}", api.getTask)
	r.Put("/tasks/{id}", api.updateTask)
	r.Delete("/tasks/{id}", api.deleteTask)
	return r
}

// createUser godoc
//
//	@Summary	Создать пользователя
//	@Tags		users
//	@Accept		json
//	@Produce	json
//	@Param		request	body		createUserRequest	true	"email и имя"
//	@Success	201		{object}	User
//	@Failure	400		{object}	errorResponse
//	@Failure	409		{object}	errorResponse
//	@Failure	500		{object}	errorResponse
//	@Router		/users [post]
func (a *API) createUser(w http.ResponseWriter, req *http.Request) {
	var in createUserRequest
	if err := json.NewDecoder(req.Body).Decode(&in); err != nil || in.Email == "" || in.Name == "" {
		writeError(w, http.StatusBadRequest, "email and name are required")
		return
	}
	u, err := a.st.create(req.Context(), in.Email, in.Name)
	if errors.Is(err, errEmailTaken) {
		writeError(w, http.StatusConflict, "email already taken")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, u)
}

// listUsers godoc
//
//	@Summary	Список пользователей
//	@Tags		users
//	@Produce	json
//	@Param		limit	query		int	false	"сколько вернуть (по умолчанию 50)"
//	@Success	200		{array}		User
//	@Failure	500		{object}	errorResponse
//	@Router		/users [get]
func (a *API) listUsers(w http.ResponseWriter, req *http.Request) {
	users, err := a.st.list(req.Context(), queryLimit(req))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, users)
}

// getUser godoc
//
//	@Summary	Получить пользователя
//	@Tags		users
//	@Produce	json
//	@Param		id	path		int	true	"ID пользователя"
//	@Success	200	{object}	User
//	@Failure	400	{object}	errorResponse
//	@Failure	404	{object}	errorResponse
//	@Failure	500	{object}	errorResponse
//	@Router		/users/{id} [get]
func (a *API) getUser(w http.ResponseWriter, req *http.Request) {
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	u, err := a.st.get(req.Context(), id)
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func pathID(w http.ResponseWriter, req *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(req, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}

func queryLimit(req *http.Request) int {
	limit, err := strconv.Atoi(req.URL.Query().Get("limit"))
	if err != nil || limit <= 0 || limit > 100 {
		return 50
	}
	return limit
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
