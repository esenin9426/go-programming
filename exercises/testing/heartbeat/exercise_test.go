package heartbeat

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestBeatsOnSchedule(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var at []time.Duration
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan error)
		go func() {
			done <- Heartbeat(ctx, 10*time.Second, func() error {
				at = append(at, time.Since(start))
				return nil
			})
		}()
		time.Sleep(35 * time.Second)
		synctest.Wait()
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatalf("после отмены вернулось %v, want context.Canceled", err)
		}
		want := []time.Duration{10 * time.Second, 20 * time.Second, 30 * time.Second}
		if len(at) != len(want) {
			t.Fatalf("вызовы в %v, want %v", at, want)
		}
		for i := range want {
			if at[i] != want[i] {
				t.Fatalf("вызовы в %v, want %v", at, want)
			}
		}
	})
}

func TestRetriesThenDead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		boom := errors.New("connection refused")
		var at []time.Duration
		err := Heartbeat(t.Context(), 8*time.Second, func() error {
			at = append(at, time.Since(start))
			return boom
		})
		if !errors.Is(err, ErrDead) || !errors.Is(err, boom) {
			t.Fatalf("err = %v, want ErrDead и исходную ошибку", err)
		}
		// 8s, затем 3 повтора через 2s: 10s, 12s, 14s.
		want := []time.Duration{8 * time.Second, 10 * time.Second, 12 * time.Second, 14 * time.Second}
		if len(at) != 4 {
			t.Fatalf("попытки в %v, want %v", at, want)
		}
		for i := range want {
			if at[i] != want[i] {
				t.Fatalf("попытки в %v, want %v", at, want)
			}
		}
	})
}

func TestRecoveryResetsFailures(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
		defer cancel()
		n := 0
		// Чередуем: 3 неудачи, успех, 3 неудачи, успех… — сервис жив.
		err := Heartbeat(ctx, time.Minute, func() error {
			n++
			if n%4 != 0 {
				return errors.New("временный сбой")
			}
			return nil
		})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("err = %v: после успеха счётчик неудач должен сбрасываться", err)
		}
	})
}
