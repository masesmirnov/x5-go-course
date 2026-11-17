package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

type User struct {
	ID   int    `json:"id" example:"1"`
	Name string `json:"name" example:"Alice"`
	Age  int    `json:"age" example:"30"`
}

type CreateUserRequest struct {
	Name string `json:"name" example:"Alice"`
	Age  int    `json:"age" example:"30"`
}

// createUser godoc
//
//	@Summary	Создать пользователя
//	@Tags		users
//	@Accept		json
//	@Produce	json
//	@Param		request	body		CreateUserRequest	true	"данные пользователя"
//	@Success	201		{object}	User
//	@Failure	400		{object}	ErrorResponse
//	@Router		/users [post]
func (a *API) createUser(w http.ResponseWriter, r *http.Request) {
	var in CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_JSON", "invalid json body")
		return
	}
	if strings.TrimSpace(in.Name) == "" || in.Age <= 0 {
		respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", "name required and age > 0")
		return
	}

	writeJSON(w, http.StatusCreated, a.store.CreateUser(in))
}
