package layers

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

type memRepo map[string]Account

func (m memRepo) Get(_ context.Context, id string) (Account, error) {
	a, ok := m[id]
	if !ok {
		return Account{}, fmt.Errorf("memory: %w", ErrNotFound)
	}
	return a, nil
}

func (m memRepo) Save(_ context.Context, a Account) error { m[a.ID] = a; return nil }

func TestTransfer(t *testing.T) {
	ctx := context.Background()
	repo := memRepo{"a": {"a", 1000}, "b": {"b", 0}}
	svc := NewService(repo)

	if err := svc.Transfer(ctx, "a", "b", 300); err != nil {
		t.Fatal(err)
	}
	if repo["a"].Balance != 700 || repo["b"].Balance != 300 {
		t.Fatalf("балансы %v", repo)
	}
	for _, tt := range []struct {
		from, to string
		amount   int64
		want     error
	}{
		{"a", "b", 0, ErrInvalidAmount},
		{"a", "b", -5, ErrInvalidAmount},
		{"a", "a", 10, ErrInvalidAmount},
		{"a", "x", 10, ErrNotFound},
		{"x", "a", 10, ErrNotFound},
		{"b", "a", 301, ErrInsufficientFunds},
	} {
		err := svc.Transfer(ctx, tt.from, tt.to, tt.amount)
		if !errors.Is(err, tt.want) {
			t.Errorf("Transfer(%s→%s, %d) = %v, want %v", tt.from, tt.to, tt.amount, err, tt.want)
		}
	}
	if repo["a"].Balance != 700 || repo["b"].Balance != 300 {
		t.Fatalf("неудачные переводы не должны менять балансы: %v", repo)
	}
}

func TestHTTPStatus(t *testing.T) {
	for err, want := range map[error]int{
		nil:                              200,
		ErrInvalidAmount:                 400,
		fmt.Errorf("x: %w", ErrNotFound): 404,
		ErrInsufficientFunds:             409,
		errors.New("connection refused"): 500,
	} {
		if got := HTTPStatus(err); got != want {
			t.Errorf("HTTPStatus(%v) = %d, want %d", err, got, want)
		}
	}
}
