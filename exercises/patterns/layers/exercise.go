//go:build !solution

// Упражнение: сервисный слой и ошибки предметной области.
//
// Перевод денег между счетами. Хранилище описано интерфейсом Repository
// (в тестах — реализация в памяти). Реализуйте:
//
//   - Service.Transfer(ctx, from, to, amount):
//     сумма должна быть больше нуля, иначе ErrInvalidAmount;
//     нельзя переводить на тот же счёт — тоже ErrInvalidAmount;
//     несуществующий счёт — ошибка, для которой errors.Is(err, ErrNotFound);
//     не хватает денег — ErrInsufficientFunds, и балансы не меняются;
//     иначе списать с from, зачислить на to и сохранить оба счёта
//     через repo.Save.
//   - HTTPStatus(err) — код ответа для ошибки: nil → 200,
//     ErrInvalidAmount → 400, ErrNotFound → 404,
//     ErrInsufficientFunds → 409, всё остальное → 500. Ошибки могут быть
//     обёрнуты через fmt.Errorf("...: %w", err).
package layers

import (
	"context"
	"errors"
)

var (
	ErrNotFound          = errors.New("счёт не найден")
	ErrInvalidAmount     = errors.New("некорректная сумма")
	ErrInsufficientFunds = errors.New("недостаточно средств")
)

type Account struct {
	ID      string
	Balance int64 // в копейках: деньги не хранят во float
}

type Repository interface {
	Get(ctx context.Context, id string) (Account, error) // ErrNotFound, если нет
	Save(ctx context.Context, a Account) error
}

type Service struct{ repo Repository }

func NewService(r Repository) *Service { return &Service{repo: r} }

func (s *Service) Transfer(ctx context.Context, from, to string, amount int64) error {
	panic("TODO: реализуйте")
}

func HTTPStatus(err error) int {
	panic("TODO: реализуйте")
}
