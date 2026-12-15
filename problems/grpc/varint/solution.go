// Package varint — кодирование целых чисел в Protobuf: varint и zigzag.
//
// Varint: по 7 бит числа в байте, младшие группы первыми; старший бит байта
// равен 1, если дальше есть ещё байты. Числа до 127 занимают 1 байт,
// uint64 — до 10 байтов.
//
// Zigzag (тип sint32/sint64): отрицательные числа без него всегда занимают
// 10 байтов, поэтому знак переносится в младший бит:
// 0→0, -1→1, 1→2, -2→3, 2→4 ...
package varint

import "errors"

var (
	ErrTruncated = errors.New("varint: данные оборвались")
	ErrOverflow  = errors.New("varint: число больше 64 бит")
)

// Append дописывает v в формате varint.
func Append(b []byte, v uint64) []byte {
	for v >= 0x80 {
		b = append(b, byte(v)|0x80)
		v >>= 7
	}
	return append(b, byte(v))
}

// Consume читает varint из начала b и возвращает число и количество байтов.
func Consume(b []byte) (uint64, int, error) {
	var v uint64
	for i, c := range b {
		if i == 10 || i == 9 && c > 1 {
			return 0, 0, ErrOverflow
		}
		v |= uint64(c&0x7f) << (7 * i)
		if c < 0x80 {
			return v, i + 1, nil
		}
	}
	return 0, 0, ErrTruncated
}

// Zigzag кодирует знаковое число для sint64.
func Zigzag(v int64) uint64 { return uint64(v<<1) ^ uint64(v>>63) } //nolint:gosec // так задумано: биты, а не значение

// Unzigzag — обратное преобразование.
func Unzigzag(u uint64) int64 { return int64(u>>1) ^ -int64(u&1) } //nolint:gosec // так задумано: биты, а не значение
