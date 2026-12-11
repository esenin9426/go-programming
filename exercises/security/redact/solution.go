//go:build solution

package redact

import (
	"log/slog"
	"net/url"
)

type Secret string

func (s Secret) Reveal() string { return string(s) }

const hidden = "[скрыто]"

func (Secret) String() string               { return hidden }
func (Secret) GoString() string             { return hidden }
func (Secret) LogValue() slog.Value         { return slog.StringValue(hidden) }
func (Secret) MarshalJSON() ([]byte, error) { return []byte(`"` + hidden + `"`), nil }

func RedactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "[некорректный URL]"
	}
	return u.Redacted()
}
