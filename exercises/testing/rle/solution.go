//go:build solution

package rle

import "errors"

var ErrCorrupt = errors.New("rle: повреждённые данные")

func Encode(data []byte) []byte {
	var out []byte
	for i := 0; i < len(data); {
		j := i + 1
		for j < len(data) && data[j] == data[i] && j-i < 255 {
			j++
		}
		out = append(out, byte(j-i), data[i]) //nolint:gosec // j-i не больше 255 по условию цикла
		i = j
	}
	return out
}

func Decode(enc []byte) ([]byte, error) {
	if len(enc)%2 != 0 {
		return nil, ErrCorrupt
	}
	var out []byte
	for i := 0; i < len(enc); i += 2 {
		n := int(enc[i])
		if n == 0 {
			return nil, ErrCorrupt
		}
		for range n {
			out = append(out, enc[i+1])
		}
	}
	return out, nil
}
