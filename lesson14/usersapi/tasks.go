package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

type Task struct {
	ID        int64     `db:"id" json:"id" example:"1"`
	UserID    int64     `db:"user_id" json:"user_id" example:"1"`
	Title     string    `db:"title" json:"title" example:"Сдать ДЗ"`
	Done      bool      `db:"done" json:"done" example:"false"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type createTaskRequest struct {
	UserID int64  `json:"user_id" example:"1"`
	Title  string `json:"title" example:"Сдать ДЗ"`
}

type updateTaskRequest struct {
	Title string `json:"title" example:"Сдать ДЗ"`
	Done  bool   `json:"done" example:"true"`
}

var errTaskNotFound = errors.New("task not found")

func (s *store) createTask(ctx context.Context, userID int64, title string) (Task, error) {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return Task{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var exists bool
	if err := tx.GetContext(ctx, &exists,
		`SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, userID); err != nil {
		return Task{}, err
	}
	if !exists {
		return Task{}, errNotFound
	}

	var t Task
	err = tx.GetContext(ctx, &t,
		`INSERT INTO tasks (user_id, title) VALUES ($1, $2)
		 RETURNING id, user_id, title, done, created_at`, userID, title)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return Task{}, errNotFound
	}
	if err != nil {
		return Task{}, err
	}
	return t, tx.Commit()
}

func (s *store) getTask(ctx context.Context, id int64) (Task, error) {
	var t Task
	err := s.db.GetContext(ctx, &t,
		`SELECT id, user_id, title, done, created_at FROM tasks WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Task{}, errTaskNotFound
	}
	return t, err
}

func (s *store) listTasks(ctx context.Context, limit int) ([]Task, error) {
	tasks := []Task{}
	err := s.db.SelectContext(ctx, &tasks,
		`SELECT id, user_id, title, done, created_at FROM tasks ORDER BY id LIMIT $1`, limit)
	return tasks, err
}

func (s *store) updateTask(ctx context.Context, id int64, title string, done bool) (Task, error) {
	var t Task
	err := s.db.GetContext(ctx, &t,
		`UPDATE tasks SET title = $2, done = $3 WHERE id = $1
		 RETURNING id, user_id, title, done, created_at`, id, title, done)
	if errors.Is(err, sql.ErrNoRows) {
		return Task{}, errTaskNotFound
	}
	return t, err
}

func (s *store) deleteTask(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM tasks WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errTaskNotFound
	}
	return nil
}

// createTask godoc
//
//	@Summary	Создать задачу
//	@Tags		tasks
//	@Accept		json
//	@Produce	json
//	@Param		request	body		createTaskRequest	true	"владелец и заголовок"
//	@Success	201		{object}	Task
//	@Failure	400		{object}	errorResponse
//	@Failure	404		{object}	errorResponse
//	@Failure	500		{object}	errorResponse
//	@Router		/tasks [post]
func (a *API) createTask(w http.ResponseWriter, req *http.Request) {
	var in createTaskRequest
	if err := json.NewDecoder(req.Body).Decode(&in); err != nil || in.UserID <= 0 || strings.TrimSpace(in.Title) == "" {
		writeError(w, http.StatusBadRequest, "user_id and title are required")
		return
	}
	t, err := a.st.createTask(req.Context(), in.UserID, in.Title)
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

// listTasks godoc
//
//	@Summary	Список задач
//	@Tags		tasks
//	@Produce	json
//	@Param		limit	query		int	false	"сколько вернуть (по умолчанию 50)"
//	@Success	200		{array}		Task
//	@Failure	500		{object}	errorResponse
//	@Router		/tasks [get]
func (a *API) listTasks(w http.ResponseWriter, req *http.Request) {
	tasks, err := a.st.listTasks(req.Context(), queryLimit(req))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, tasks)
}

// getTask godoc
//
//	@Summary	Получить задачу
//	@Tags		tasks
//	@Produce	json
//	@Param		id	path		int	true	"ID задачи"
//	@Success	200	{object}	Task
//	@Failure	400	{object}	errorResponse
//	@Failure	404	{object}	errorResponse
//	@Failure	500	{object}	errorResponse
//	@Router		/tasks/{id} [get]
func (a *API) getTask(w http.ResponseWriter, req *http.Request) {
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	t, err := a.st.getTask(req.Context(), id)
	writeTask(w, t, err)
}

// updateTask godoc
//
//	@Summary	Заменить задачу
//	@Tags		tasks
//	@Accept		json
//	@Produce	json
//	@Param		id		path		int					true	"ID задачи"
//	@Param		request	body		updateTaskRequest	true	"заголовок и статус"
//	@Success	200		{object}	Task
//	@Failure	400		{object}	errorResponse
//	@Failure	404		{object}	errorResponse
//	@Failure	500		{object}	errorResponse
//	@Router		/tasks/{id} [put]
func (a *API) updateTask(w http.ResponseWriter, req *http.Request) {
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	var in updateTaskRequest
	if err := json.NewDecoder(req.Body).Decode(&in); err != nil || strings.TrimSpace(in.Title) == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	t, err := a.st.updateTask(req.Context(), id, in.Title, in.Done)
	writeTask(w, t, err)
}

// deleteTask godoc
//
//	@Summary	Удалить задачу
//	@Tags		tasks
//	@Param		id	path	int	true	"ID задачи"
//	@Success	204
//	@Failure	400	{object}	errorResponse
//	@Failure	404	{object}	errorResponse
//	@Failure	500	{object}	errorResponse
//	@Router		/tasks/{id} [delete]
func (a *API) deleteTask(w http.ResponseWriter, req *http.Request) {
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	err := a.st.deleteTask(req.Context(), id)
	if errors.Is(err, errTaskNotFound) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeTask(w http.ResponseWriter, t Task, err error) {
	if errors.Is(err, errTaskNotFound) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, t)
}
