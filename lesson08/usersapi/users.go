package usersapi

import (
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"sync"
)

var (
	ErrNameRequired = errors.New("name is required")
	ErrInvalidAge   = errors.New("age must be > 0")
	ErrNotFound     = errors.New("user not found")
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func validateUser(name string, age int) error {
	if strings.TrimSpace(name) == "" {
		return ErrNameRequired
	}
	if age <= 0 {
		return ErrInvalidAge
	}
	return nil
}

type Store struct {
	mu    sync.Mutex
	users map[string]User
	seq   int
}

func NewStore() *Store {
	return &Store{users: make(map[string]User)}
}

func (s *Store) Create(name string, age int) User {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	u := User{ID: "usr-" + strconv.Itoa(s.seq), Name: name, Age: age}
	s.users[u.ID] = u
	slog.Info("user saved", "user_id", u.ID)
	return u
}

func (s *Store) Get(id string) (User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}
