package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func do(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestEndpoints(t *testing.T) {
	tests := []struct {
		name   string
		method string
		target string
		body   string
		want   int
	}{
		{"status ok", http.MethodGet, "/api/v1/status", "", http.StatusOK},
		{"create user ok", http.MethodPost, "/api/v1/users", `{"name":"Alice","age":30}`, http.StatusCreated},
		{"create user empty name", http.MethodPost, "/api/v1/users", `{"name":"","age":30}`, http.StatusBadRequest},
		{"create user bad age", http.MethodPost, "/api/v1/users", `{"name":"Alice","age":0}`, http.StatusBadRequest},
		{"create user broken json", http.MethodPost, "/api/v1/users", `{`, http.StatusBadRequest},
		{"list tasks ok", http.MethodGet, "/api/v1/tasks", "", http.StatusOK},
		{"list tasks bad limit", http.MethodGet, "/api/v1/tasks?limit=1000", "", http.StatusBadRequest},
		{"list tasks bad offset", http.MethodGet, "/api/v1/tasks?offset=-1", "", http.StatusBadRequest},
		{"list tasks limit not a number", http.MethodGet, "/api/v1/tasks?limit=abc", "", http.StatusBadRequest},
		{"create task ok", http.MethodPost, "/api/v1/tasks", `{"title":"Сдать ДЗ"}`, http.StatusCreated},
		{"create task empty title", http.MethodPost, "/api/v1/tasks", `{"title":"  "}`, http.StatusBadRequest},
		{"create task broken json", http.MethodPost, "/api/v1/tasks", `{`, http.StatusBadRequest},
		{"get task bad id", http.MethodGet, "/api/v1/tasks/abc", "", http.StatusBadRequest},
		{"get task not found", http.MethodGet, "/api/v1/tasks/42", "", http.StatusNotFound},
		{"update task bad id", http.MethodPut, "/api/v1/tasks/abc", `{"title":"x"}`, http.StatusBadRequest},
		{"update task empty title", http.MethodPut, "/api/v1/tasks/42", `{"title":""}`, http.StatusBadRequest},
		{"update task not found", http.MethodPut, "/api/v1/tasks/42", `{"title":"x"}`, http.StatusNotFound},
		{"delete task bad id", http.MethodDelete, "/api/v1/tasks/abc", "", http.StatusBadRequest},
		{"delete task not found", http.MethodDelete, "/api/v1/tasks/42", "", http.StatusNotFound},
		{"swagger docs", http.MethodGet, "/swagger/doc.json", "", http.StatusOK},
	}

	h := newRouter()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, h, tt.method, tt.target, tt.body)
			if rec.Code != tt.want {
				t.Fatalf("got status %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func TestTaskCRUD(t *testing.T) {
	h := newRouter()

	rec := do(t, h, http.MethodPost, "/api/v1/tasks", `{"title":"Сдать ДЗ"}`)
	var created Task
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatalf("decode created task: %v", err)
	}
	if created.ID != 1 || created.Title != "Сдать ДЗ" || created.Done {
		t.Fatalf("unexpected created task: %+v", created)
	}

	rec = do(t, h, http.MethodPut, "/api/v1/tasks/1", `{"title":"Сдать ДЗ","done":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update: got status %d, want 200", rec.Code)
	}

	rec = do(t, h, http.MethodGet, "/api/v1/tasks/1", "")
	var got Task
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode task: %v", err)
	}
	if !got.Done {
		t.Fatalf("task not updated: %+v", got)
	}

	rec = do(t, h, http.MethodDelete, "/api/v1/tasks/1", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete: got status %d, want 204", rec.Code)
	}

	rec = do(t, h, http.MethodGet, "/api/v1/tasks/1", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get after delete: got status %d, want 404", rec.Code)
	}
}

func TestListTasksPagination(t *testing.T) {
	h := newRouter()
	for _, title := range []string{"первая", "вторая", "третья"} {
		do(t, h, http.MethodPost, "/api/v1/tasks", `{"title":"`+title+`"}`)
	}

	tests := []struct {
		name   string
		target string
		ids    []int
	}{
		{"default page", "/api/v1/tasks", []int{1, 2, 3}},
		{"second page", "/api/v1/tasks?limit=2&offset=2", []int{3}},
		{"offset past end", "/api/v1/tasks?offset=10", []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var page TasksListResponse
			if err := json.NewDecoder(do(t, h, http.MethodGet, tt.target, "").Body).Decode(&page); err != nil {
				t.Fatalf("decode page: %v", err)
			}
			if page.Total != 3 || len(page.Items) != len(tt.ids) {
				t.Fatalf("unexpected page: %+v", page)
			}
			for i, id := range tt.ids {
				if page.Items[i].ID != id {
					t.Fatalf("item %d: got id %d, want %d", i, page.Items[i].ID, id)
				}
			}
		})
	}
}

func TestErrorContract(t *testing.T) {
	rec := do(t, newRouter(), http.MethodPost, "/api/v1/tasks", `{"title":""}`)

	var body ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	if body.Error == "" || body.Code != "VALIDATION_ERROR" {
		t.Fatalf("unexpected error body: %+v", body)
	}
}
