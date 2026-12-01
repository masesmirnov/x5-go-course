package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testRouter(t *testing.T) http.Handler {
	t.Helper()
	db, err := openDB(context.Background(), dsn())
	if err != nil {
		t.Skipf("postgres недоступен (%v): поднимите базу и накатите миграции", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return newRouter(newStore(db))
}

func do(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.NewDecoder(rec.Body).Decode(v); err != nil {
		t.Fatalf("decode %s: %v", rec.Body.String(), err)
	}
}

func newUser(t *testing.T, h http.Handler) User {
	t.Helper()
	email := fmt.Sprintf("user-%d@campus.local", time.Now().UnixNano())
	rec := do(t, h, http.MethodPost, "/users", `{"email":"`+email+`","name":"Alice"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create user: got status %d, body %s", rec.Code, rec.Body.String())
	}
	var u User
	decode(t, rec, &u)
	return u
}

func TestSwaggerDocs(t *testing.T) {
	rec := do(t, newRouter(newStore(nil)), http.MethodGet, "/swagger/doc.json", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}
}

func TestUsers(t *testing.T) {
	h := testRouter(t)
	u := newUser(t, h)
	if u.ID == 0 || u.Name != "Alice" || u.Status != "active" {
		t.Fatalf("unexpected user: %+v", u)
	}

	tests := []struct {
		name   string
		method string
		target string
		body   string
		want   int
	}{
		{"duplicate email", http.MethodPost, "/users", `{"email":"` + u.Email + `","name":"Bob"}`, http.StatusConflict},
		{"empty name", http.MethodPost, "/users", `{"email":"x@campus.local","name":""}`, http.StatusBadRequest},
		{"broken json", http.MethodPost, "/users", `{`, http.StatusBadRequest},
		{"get", http.MethodGet, fmt.Sprintf("/users/%d", u.ID), "", http.StatusOK},
		{"get bad id", http.MethodGet, "/users/abc", "", http.StatusBadRequest},
		{"get missing", http.MethodGet, "/users/999999999", "", http.StatusNotFound},
		{"list", http.MethodGet, "/users?limit=5", "", http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, h, tt.method, tt.target, tt.body)
			if rec.Code != tt.want {
				t.Fatalf("got status %d, want %d, body %s", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}

func TestTaskCRUD(t *testing.T) {
	h := testRouter(t)
	u := newUser(t, h)

	rec := do(t, h, http.MethodPost, "/tasks", fmt.Sprintf(`{"user_id":%d,"title":"Сдать ДЗ"}`, u.ID))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: got status %d, body %s", rec.Code, rec.Body.String())
	}
	var created Task
	decode(t, rec, &created)
	if created.UserID != u.ID || created.Title != "Сдать ДЗ" || created.Done {
		t.Fatalf("unexpected task: %+v", created)
	}
	path := fmt.Sprintf("/tasks/%d", created.ID)

	rec = do(t, h, http.MethodPut, path, `{"title":"Сдать ДЗ","done":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update: got status %d", rec.Code)
	}

	var got Task
	decode(t, do(t, h, http.MethodGet, path, ""), &got)
	if !got.Done {
		t.Fatalf("task not updated: %+v", got)
	}

	var tasks []Task
	decode(t, do(t, h, http.MethodGet, "/tasks?limit=100", ""), &tasks)
	if len(tasks) == 0 {
		t.Fatal("list: got no tasks")
	}

	if rec := do(t, h, http.MethodDelete, path, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: got status %d, want 204", rec.Code)
	}
	if rec := do(t, h, http.MethodGet, path, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("get after delete: got status %d, want 404", rec.Code)
	}
}

func TestTaskErrors(t *testing.T) {
	h := testRouter(t)
	u := newUser(t, h)

	tests := []struct {
		name   string
		method string
		target string
		body   string
		want   int
	}{
		{"create broken json", http.MethodPost, "/tasks", `{`, http.StatusBadRequest},
		{"create empty title", http.MethodPost, "/tasks", fmt.Sprintf(`{"user_id":%d,"title":" "}`, u.ID), http.StatusBadRequest},
		{"create without user", http.MethodPost, "/tasks", `{"title":"Сдать ДЗ"}`, http.StatusBadRequest},
		{"create for missing user", http.MethodPost, "/tasks", `{"user_id":999999999,"title":"Сдать ДЗ"}`, http.StatusNotFound},
		{"get bad id", http.MethodGet, "/tasks/abc", "", http.StatusBadRequest},
		{"get missing", http.MethodGet, "/tasks/999999999", "", http.StatusNotFound},
		{"update bad id", http.MethodPut, "/tasks/0", `{"title":"x"}`, http.StatusBadRequest},
		{"update empty title", http.MethodPut, "/tasks/999999999", `{"title":""}`, http.StatusBadRequest},
		{"update missing", http.MethodPut, "/tasks/999999999", `{"title":"x"}`, http.StatusNotFound},
		{"delete bad id", http.MethodDelete, "/tasks/abc", "", http.StatusBadRequest},
		{"delete missing", http.MethodDelete, "/tasks/999999999", "", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, h, tt.method, tt.target, tt.body)
			if rec.Code != tt.want {
				t.Fatalf("got status %d, want %d, body %s", rec.Code, tt.want, rec.Body.String())
			}
			var body errorResponse
			decode(t, rec, &body)
			if body.Error == "" {
				t.Fatal("error body without message")
			}
		})
	}
}
