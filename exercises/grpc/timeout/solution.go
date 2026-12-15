//go:build solution

package timeout

import (
	"errors"
	"math"
	"strconv"
	"time"
)

var ErrBadTimeout = errors.New("timeout: неверный формат grpc-timeout")

const maxValue = 99_999_999 // 8 цифр

var units = []struct {
	suffix byte
	d      time.Duration
}{
	{'n', time.Nanosecond},
	{'u', time.Microsecond},
	{'m', time.Millisecond},
	{'S', time.Second},
	{'M', time.Minute},
	{'H', time.Hour},
}

func EncodeTimeout(d time.Duration) string {
	if d <= 0 {
		return "0n"
	}
	for _, u := range units {
		v := d / u.d
		if d%u.d != 0 {
			v++ // округление вверх; (d+u.d-1)/u.d переполнило бы int64 у больших d
		}
		if v <= maxValue {
			return strconv.FormatInt(int64(v), 10) + string(u.suffix)
		}
	}
	return strconv.Itoa(maxValue) + "H" // недостижимо для time.Duration
}

func ParseTimeout(s string) (time.Duration, error) {
	if len(s) < 2 || len(s) > 9 {
		return 0, ErrBadTimeout
	}
	digits, suffix := s[:len(s)-1], s[len(s)-1]
	for _, c := range []byte(digits) {
		if c < '0' || c > '9' { // strconv.ParseInt пропустил бы знак «+»
			return 0, ErrBadTimeout
		}
	}
	v, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return 0, ErrBadTimeout
	}
	for _, u := range units {
		if u.suffix == suffix {
			if v > int64(math.MaxInt64/u.d) {
				return math.MaxInt64, nil
			}
			return time.Duration(v) * u.d, nil
		}
	}
	return 0, ErrBadTimeout
}
