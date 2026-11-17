package main

import (
	"errors"
	"sync"
)

var errTaskNotFound = errors.New("task not found")

type Store struct {
	mu      sync.Mutex
	users   []User
	tasks   []Task
	userSeq int
	taskSeq int
}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) CreateUser(in CreateUserRequest) User {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.userSeq++
	u := User{ID: s.userSeq, Name: in.Name, Age: in.Age}
	s.users = append(s.users, u)
	return u
}

func (s *Store) CreateTask(in TaskRequest) Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.taskSeq++
	t := Task{ID: s.taskSeq, Title: in.Title, Done: in.Done}
	s.tasks = append(s.tasks, t)
	return t
}

func (s *Store) ListTasks(limit, offset int) TasksListResponse {
	s.mu.Lock()
	defer s.mu.Unlock()
	end := offset + limit
	if end > len(s.tasks) {
		end = len(s.tasks)
	}
	if offset > len(s.tasks) {
		offset = len(s.tasks)
	}
	return TasksListResponse{
		Items:  append([]Task{}, s.tasks[offset:end]...),
		Limit:  limit,
		Offset: offset,
		Total:  len(s.tasks),
	}
}

func (s *Store) Task(id int) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return Task{}, errTaskNotFound
}

func (s *Store) UpdateTask(id int, in TaskRequest) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, t := range s.tasks {
		if t.ID == id {
			s.tasks[i] = Task{ID: id, Title: in.Title, Done: in.Done}
			return s.tasks[i], nil
		}
	}
	return Task{}, errTaskNotFound
}

func (s *Store) DeleteTask(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, t := range s.tasks {
		if t.ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return nil
		}
	}
	return errTaskNotFound
}
