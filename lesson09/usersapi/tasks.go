package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

type Task struct {
	ID    int    `json:"id" example:"1"`
	Title string `json:"title" example:"Сдать ДЗ"`
	Done  bool   `json:"done" example:"false"`
}

type TaskRequest struct {
	Title string `json:"title" example:"Сдать ДЗ"`
	Done  bool   `json:"done" example:"false"`
}

type TasksListResponse struct {
	Items  []Task `json:"items"`
	Limit  int    `json:"limit" example:"10"`
	Offset int    `json:"offset" example:"0"`
	Total  int    `json:"total" example:"1"`
}

// listTasks godoc
//
//	@Summary	Список задач
//	@Tags		tasks
//	@Produce	json
//	@Param		limit	query		int	false	"размер страницы (1..100)"	default(10)
//	@Param		offset	query		int	false	"сдвиг от начала списка"	default(0)
//	@Success	200		{object}	TasksListResponse
//	@Failure	400		{object}	ErrorResponse
//	@Router		/tasks [get]
func (a *API) listTasks(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 10)
	offset := queryInt(r, "offset", 0)
	if limit < 1 || limit > 100 || offset < 0 {
		respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", "limit must be 1..100, offset >= 0")
		return
	}

	writeJSON(w, http.StatusOK, a.store.ListTasks(limit, offset))
}

// createTask godoc
//
//	@Summary	Создать задачу
//	@Tags		tasks
//	@Accept		json
//	@Produce	json
//	@Param		request	body		TaskRequest	true	"данные задачи"
//	@Success	201		{object}	Task
//	@Failure	400		{object}	ErrorResponse
//	@Router		/tasks [post]
func (a *API) createTask(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeTask(w, r)
	if !ok {
		return
	}

	writeJSON(w, http.StatusCreated, a.store.CreateTask(in))
}

// getTask godoc
//
//	@Summary	Получить задачу
//	@Tags		tasks
//	@Produce	json
//	@Param		id	path		int	true	"ID задачи"
//	@Success	200	{object}	Task
//	@Failure	400	{object}	ErrorResponse
//	@Failure	404	{object}	ErrorResponse
//	@Router		/tasks/{id} [get]
func (a *API) getTask(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}

	task, err := a.store.Task(id)
	if err != nil {
		respondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, task)
}

// updateTask godoc
//
//	@Summary	Заменить задачу
//	@Tags		tasks
//	@Accept		json
//	@Produce	json
//	@Param		id		path		int			true	"ID задачи"
//	@Param		request	body		TaskRequest	true	"данные задачи"
//	@Success	200		{object}	Task
//	@Failure	400		{object}	ErrorResponse
//	@Failure	404		{object}	ErrorResponse
//	@Router		/tasks/{id} [put]
func (a *API) updateTask(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}
	in, ok := decodeTask(w, r)
	if !ok {
		return
	}

	task, err := a.store.UpdateTask(id, in)
	if err != nil {
		respondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, task)
}

// deleteTask godoc
//
//	@Summary	Удалить задачу
//	@Tags		tasks
//	@Param		id	path	int	true	"ID задачи"
//	@Success	204
//	@Failure	400	{object}	ErrorResponse
//	@Failure	404	{object}	ErrorResponse
//	@Router		/tasks/{id} [delete]
func (a *API) deleteTask(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}

	if err := a.store.DeleteTask(id); err != nil {
		respondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func taskID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", "invalid id")
		return 0, false
	}
	return id, true
}

func decodeTask(w http.ResponseWriter, r *http.Request) (TaskRequest, bool) {
	var in TaskRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_JSON", "invalid json body")
		return in, false
	}
	if strings.TrimSpace(in.Title) == "" {
		respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", "title required")
		return in, false
	}
	return in, true
}
