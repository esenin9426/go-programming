//go:build solution

package layers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

var (
	ErrNotFound          = errors.New("счёт не найден")
	ErrInvalidAmount     = errors.New("некорректная сумма")
	ErrInsufficientFunds = errors.New("недостаточно средств")
)

type Account struct {
	ID      string
	Balance int64
}

type Repository interface {
	Get(ctx context.Context, id string) (Account, error)
	Save(ctx context.Context, a Account) error
}

type Service struct{ repo Repository }

func NewService(r Repository) *Service { return &Service{repo: r} }

func (s *Service) Transfer(ctx context.Context, from, to string, amount int64) error {
	if amount <= 0 || from == to {
		return ErrInvalidAmount
	}
	src, err := s.repo.Get(ctx, from)
	if err != nil {
		return fmt.Errorf("счёт списания %s: %w", from, err)
	}
	dst, err := s.repo.Get(ctx, to)
	if err != nil {
		return fmt.Errorf("счёт зачисления %s: %w", to, err)
	}
	if src.Balance < amount {
		return ErrInsufficientFunds
	}
	src.Balance -= amount
	dst.Balance += amount
	// В реальном сервисе оба Save — в одной транзакции (см. урок про слои).
	if err := s.repo.Save(ctx, src); err != nil {
		return err
	}
	return s.repo.Save(ctx, dst)
}

func HTTPStatus(err error) int {
	switch {
	case err == nil:
		return http.StatusOK
	case errors.Is(err, ErrInvalidAmount):
		return http.StatusBadRequest
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrInsufficientFunds):
		return http.StatusConflict
	}
	return http.StatusInternalServerError
}
