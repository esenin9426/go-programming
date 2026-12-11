package note

import (
	"context"
	"strings"
	"time"
)

// Repository — то, что сервису нужно от хранилища. Интерфейс объявлен
// здесь, у потребителя, и содержит только используемые методы. Реализации
// (memory, postgres) лежат в других пакетах и про этот интерфейс не знают:
// в Go интерфейсы реализуются неявно.
type Repository interface {
	Create(ctx context.Context, n Note) (Note, error)
	Get(ctx context.Context, id int64) (Note, error)
	ListByOwner(ctx context.Context, owner string) ([]Note, error)
	Delete(ctx context.Context, id int64) error
}

// Service — сценарии использования (use cases).
type Service struct {
	repo Repository
	now  func() time.Time
}

// NewService получает зависимости явно, через параметры конструктора.
func NewService(repo Repository, now func() time.Time) *Service {
	return &Service{repo: repo, now: now}
}

func (s *Service) Create(ctx context.Context, owner, title, body string) (Note, error) {
	if err := Validate(title, body); err != nil {
		return Note{}, err
	}
	return s.repo.Create(ctx, Note{
		Owner: owner, Title: strings.TrimSpace(title), Body: body, CreatedAt: s.now(),
	})
}

func (s *Service) Get(ctx context.Context, owner string, id int64) (Note, error) {
	n, err := s.repo.Get(ctx, id)
	if err != nil {
		return Note{}, err
	}
	if n.Owner != owner {
		// Не выдаём, что чужая заметка существует: для клиента это «не найдено».
		return Note{}, ErrNotFound
	}
	return n, nil
}

func (s *Service) List(ctx context.Context, owner string) ([]Note, error) {
	return s.repo.ListByOwner(ctx, owner)
}

func (s *Service) Delete(ctx context.Context, owner string, id int64) error {
	if _, err := s.Get(ctx, owner, id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}
