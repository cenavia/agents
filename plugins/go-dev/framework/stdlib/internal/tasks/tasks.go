package tasks

import (
	"errors"
	"strings"
	"sync"
)

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

var ErrInvalid = errors.New("title must contain 1-120 characters")

type Store struct {
	mu    sync.Mutex
	items []Task
	next  int
}

func New() *Store             { return &Store{items: []Task{}} }
func (s *Store) List() []Task { s.mu.Lock(); defer s.mu.Unlock(); return append([]Task{}, s.items...) }
func (s *Store) Create(title string) (Task, error) {
	title = strings.TrimSpace(title)
	if len([]rune(title)) == 0 || len([]rune(title)) > 120 {
		return Task{}, ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	t := Task{s.next, title}
	s.items = append(s.items, t)
	return t, nil
}
