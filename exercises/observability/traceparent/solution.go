//go:build solution

package traceparent

import (
	"encoding/hex"
	"errors"
)

var ErrInvalid = errors.New("traceparent: неверный заголовок")

type TraceParent struct {
	TraceID  [16]byte
	ParentID [8]byte
	Flags    byte
}

func Parse(s string) (TraceParent, error) {
	var tp TraceParent
	if len(s) != 55 || s[2] != '-' || s[35] != '-' || s[52] != '-' || s[:2] != "00" {
		return tp, ErrInvalid
	}
	var flags [1]byte
	for _, f := range []struct {
		dst []byte
		src string
	}{
		{tp.TraceID[:], s[3:35]},
		{tp.ParentID[:], s[36:52]},
		{flags[:], s[53:55]},
	} {
		if !lowerHex(f.src) {
			return TraceParent{}, ErrInvalid
		}
		if _, err := hex.Decode(f.dst, []byte(f.src)); err != nil {
			return TraceParent{}, ErrInvalid
		}
	}
	if tp.TraceID == [16]byte{} || tp.ParentID == [8]byte{} {
		return TraceParent{}, ErrInvalid
	}
	tp.Flags = flags[0]
	return tp, nil
}

// lowerHex нужен потому, что hex.Decode принимает и заглавные буквы.
func lowerHex(s string) bool {
	for i := range len(s) {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func (tp TraceParent) Sampled() bool { return tp.Flags&1 == 1 }

func (tp TraceParent) String() string {
	return "00-" + hex.EncodeToString(tp.TraceID[:]) + "-" +
		hex.EncodeToString(tp.ParentID[:]) + "-" + hex.EncodeToString([]byte{tp.Flags})
}
