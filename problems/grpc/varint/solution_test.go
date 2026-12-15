package varint

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
)

func TestKnownValues(t *testing.T) {
	for _, c := range []struct {
		v    uint64
		want []byte
	}{
		{0, []byte{0}},
		{1, []byte{1}},
		{127, []byte{0x7f}},
		{128, []byte{0x80, 0x01}},
		{300, []byte{0xac, 0x02}}, // пример из документации Protobuf
		{math.MaxUint64, []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}},
	} {
		if got := Append(nil, c.v); !bytes.Equal(got, c.want) {
			t.Errorf("Append(%d) = % x, want % x", c.v, got, c.want)
		}
	}
	for v, want := range map[int64]uint64{0: 0, -1: 1, 1: 2, -2: 3, 2: 4, math.MinInt64: math.MaxUint64} {
		if got := Zigzag(v); got != want {
			t.Errorf("Zigzag(%d) = %d, want %d", v, got, want)
		}
	}
}

func TestErrors(t *testing.T) {
	if _, _, err := Consume([]byte{0x80, 0x80}); !errors.Is(err, ErrTruncated) {
		t.Errorf("оборванное: %v", err)
	}
	over := bytes.Repeat([]byte{0xff}, 10)
	over = append(over, 1)
	if _, _, err := Consume(over); !errors.Is(err, ErrOverflow) {
		t.Errorf("11 байтов: %v", err)
	}
	if _, _, err := Consume([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x02}); !errors.Is(err, ErrOverflow) {
		t.Errorf("65-й бит: %v", err)
	}
}

// Дифференциальный фаззинг против двух эталонов: encoding/binary из
// стандартной библиотеки и protowire из официального Go-пакета Protobuf.
func FuzzAgainstReference(f *testing.F) {
	f.Add(uint64(300), int64(-2), []byte{0x80, 0x01})
	f.Fuzz(func(t *testing.T, u uint64, s int64, raw []byte) {
		enc := Append(nil, u)
		if !bytes.Equal(enc, binary.AppendUvarint(nil, u)) || !bytes.Equal(enc, protowire.AppendVarint(nil, u)) {
			t.Fatalf("Append(%d) = % x", u, enc)
		}
		if got, n, err := Consume(enc); err != nil || got != u || n != len(enc) {
			t.Fatalf("Consume(% x) = %d, %d, %v", enc, got, n, err)
		}
		if Zigzag(s) != protowire.EncodeZigZag(s) || Unzigzag(Zigzag(s)) != s {
			t.Fatalf("zigzag(%d)", s)
		}
		// Произвольные байты: наш ответ совпадает с protowire.
		v, n, err := Consume(raw)
		wv, wn := protowire.ConsumeVarint(raw)
		if (err == nil) != (wn > 0) || err == nil && (v != wv || n != wn) {
			t.Fatalf("Consume(% x) = %d, %d, %v; protowire: %d, %d", raw, v, n, err, wv, wn)
		}
	})
}
