//go:build solution

package heartbeat

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrDead = errors.New("heartbeat: сервис не отвечает")

func Heartbeat(ctx context.Context, interval time.Duration, beat func() error) error {
	timer := time.NewTimer(interval)
	defer timer.Stop()
	failures := 0
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
		if err := beat(); err != nil {
			failures++
			if failures > 3 {
				return fmt.Errorf("%w: %w", ErrDead, err)
			}
			timer.Reset(interval / 4)
			continue
		}
		failures = 0
		timer.Reset(interval)
	}
}
