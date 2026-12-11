//go:build solution

package envconfig

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"
)

type Config struct {
	Port            int
	DatabaseURL     string
	LogLevel        string
	ShutdownTimeout time.Duration
}

func Load(getenv func(string) string) (Config, error) {
	c := Config{Port: 8080, LogLevel: "info", ShutdownTimeout: 10 * time.Second}
	var errs []error
	if v := getenv("PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 || p > 65535 {
			errs = append(errs, fmt.Errorf("PORT: %q — не порт 1..65535", v))
		} else {
			c.Port = p
		}
	}
	if c.DatabaseURL = getenv("DATABASE_URL"); c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL: обязательная переменная не задана"))
	}
	if v := getenv("LOG_LEVEL"); v != "" {
		if !slices.Contains([]string{"debug", "info", "warn", "error"}, v) {
			errs = append(errs, fmt.Errorf("LOG_LEVEL: неизвестный уровень %q", v))
		} else {
			c.LogLevel = v
		}
	}
	if v := getenv("SHUTDOWN_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT: %q — нужна длительность вроде 15s", v))
		} else {
			c.ShutdownTimeout = d
		}
	}
	return c, errors.Join(errs...)
}
