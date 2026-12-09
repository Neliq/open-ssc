package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Todo is a single item on the list. Its JSON shape is what the frontend sees
// through the generated bindings.
type Todo struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"createdAt"`
}

// TodoService keeps the todo list in memory and persists it to a JSON file in
// the user's config directory after every change.
type TodoService struct {
	mu    sync.Mutex
	path  string
	todos []Todo
}

var ErrNotFound = errors.New("todo not found")

func NewTodoService() (*TodoService, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	s := &TodoService{path: filepath.Join(dir, "wails-todo", "todos.json")}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

// List returns all todos, oldest first.
func (s *TodoService) List() []Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.todos)
}

// Add creates a todo with the given title and returns it.
func (s *TodoService) Add(title string) (Todo, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Todo{}, errors.New("title must not be empty")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t := Todo{ID: uuid.NewString(), Title: title, CreatedAt: time.Now()}
	s.todos = append(s.todos, t)
	return t, s.save()
}

// Toggle flips the done state of the todo with the given id.
func (s *TodoService) Toggle(id string) (Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.index(id)
	if i < 0 {
		return Todo{}, ErrNotFound
	}
	s.todos[i].Done = !s.todos[i].Done
	return s.todos[i], s.save()
}

// Rename changes the title of the todo with the given id.
func (s *TodoService) Rename(id, title string) (Todo, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Todo{}, errors.New("title must not be empty")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.index(id)
	if i < 0 {
		return Todo{}, ErrNotFound
	}
	s.todos[i].Title = title
	return s.todos[i], s.save()
}

// Delete removes the todo with the given id.
func (s *TodoService) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.index(id)
	if i < 0 {
		return ErrNotFound
	}
	s.todos = slices.Delete(s.todos, i, i+1)
	return s.save()
}

// ClearCompleted removes every todo that is done and returns how many went.
func (s *TodoService) ClearCompleted() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	before := len(s.todos)
	s.todos = slices.DeleteFunc(s.todos, func(t Todo) bool { return t.Done })
	return before - len(s.todos), s.save()
}

func (s *TodoService) index(id string) int {
	return slices.IndexFunc(s.todos, func(t Todo) bool { return t.ID == id })
}

func (s *TodoService) load() error {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		s.todos = []Todo{}
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &s.todos)
}

// save writes the list atomically: to a temp file first, then renamed over.
func (s *TodoService) save() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.todos, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
