// Package memory — хранилище заметок в памяти. Годится для тестов и
// прототипа; в продакшене его заменяет реализация на PostgreSQL с теми же
// методами, и ни сервис, ни HTTP-слой при этом не меняются.
package memory

import (
	"context"
	"slices"
	"sync"

	"github.com/esenin9426/go-programming/examples/patterns/notes/internal/note"
)

type Store struct {
	mu     sync.RWMutex
	nextID int64
	notes  map[int64]note.Note
}

func New() *Store { return &Store{notes: map[int64]note.Note{}} }

func (s *Store) Create(_ context.Context, n note.Note) (note.Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	n.ID = s.nextID
	s.notes[n.ID] = n
	return n, nil
}

func (s *Store) Get(_ context.Context, id int64) (note.Note, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n, ok := s.notes[id]
	if !ok {
		return note.Note{}, note.ErrNotFound
	}
	return n, nil
}

func (s *Store) ListByOwner(_ context.Context, owner string) ([]note.Note, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []note.Note
	for _, n := range s.notes {
		if n.Owner == owner {
			out = append(out, n)
		}
	}
	slices.SortFunc(out, func(a, b note.Note) int { return int(a.ID - b.ID) })
	return out, nil
}

func (s *Store) Delete(_ context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.notes, id)
	return nil
}
