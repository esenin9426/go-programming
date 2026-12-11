//go:build solution

package kvparse

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNoEquals  = errors.New("нет знака =")
	ErrEmptyKey  = errors.New("пустой ключ")
	ErrDuplicate = errors.New("ключ повторяется")
)

type LineError struct {
	Line int
	Err  error
}

func (e *LineError) Error() string { return fmt.Sprintf("строка %d: %v", e.Line, e.Err) }
func (e *LineError) Unwrap() error { return e.Err }

func Parse(text string) (map[string]string, error) {
	out := map[string]string{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		var err error
		switch {
		case !ok:
			err = ErrNoEquals
		case k == "":
			err = ErrEmptyKey
		default:
			if _, dup := out[k]; dup {
				err = ErrDuplicate
			}
		}
		if err != nil {
			return nil, &LineError{Line: i + 1, Err: err}
		}
		out[k] = v
	}
	return out, nil
}
