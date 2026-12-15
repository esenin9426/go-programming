package frame

import (
	"bytes"
	"errors"
	"io"
	"testing"
	"testing/iotest"
)

func TestRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	msgs := [][]byte{[]byte("привет"), {}, bytes.Repeat([]byte{7}, 70000)}
	for i, m := range msgs {
		if err := WriteMessage(&buf, m, i == 1); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(buf.Bytes()[:5], []byte{0, 0, 0, 0, 12}) {
		t.Fatalf("заголовок первого кадра = % x, want 00 00 00 00 0c", buf.Bytes()[:5])
	}
	// OneByteReader: каждый Read отдаёт один байт — решение не должно
	// рассчитывать, что кадр придёт целиком за один вызов.
	r := iotest.OneByteReader(&buf)
	for i, want := range msgs {
		got, comp, err := ReadMessage(r, 1<<20)
		if err != nil || !bytes.Equal(got, want) || comp != (i == 1) {
			t.Fatalf("кадр %d: len=%d comp=%v err=%v", i, len(got), comp, err)
		}
	}
	if _, _, err := ReadMessage(r, 1<<20); !errors.Is(err, io.EOF) {
		t.Fatalf("после последнего кадра: %v, want io.EOF", err)
	}
}

func TestErrors(t *testing.T) {
	cases := []struct {
		name string
		in   []byte
		want error
	}{
		{"оборван заголовок", []byte{0, 0, 0}, io.ErrUnexpectedEOF},
		{"оборвано тело", []byte{0, 0, 0, 0, 5, 'a', 'b'}, io.ErrUnexpectedEOF},
		{"заголовок без тела", []byte{0, 0, 0, 0, 5}, io.ErrUnexpectedEOF},
		{"неверный флаг", []byte{2, 0, 0, 0, 0}, ErrBadFlag},
		{"слишком большое", []byte{0, 0xff, 0xff, 0xff, 0xff}, ErrTooLarge},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := ReadMessage(bytes.NewReader(c.in), 1024)
			if !errors.Is(err, c.want) {
				t.Errorf("err = %v, want %v", err, c.want)
			}
		})
	}
	// Ошибка чтения передаётся как есть.
	boom := errors.New("connection reset")
	if _, _, err := ReadMessage(iotest.ErrReader(boom), 10); !errors.Is(err, boom) {
		t.Errorf("err = %v, want %v", err, boom)
	}
}

func TestTooLargeDoesNotAllocate(t *testing.T) {
	hdr := []byte{0, 0x7f, 0xff, 0xff, 0xff} // ~2 ГБ
	allocs := testing.AllocsPerRun(10, func() {
		_, _, _ = ReadMessage(bytes.NewReader(hdr), 1024)
	})
	if allocs > 2 {
		t.Errorf("%v аллокаций: память под сообщение выделять нельзя", allocs)
	}
}

func FuzzReadMessage(f *testing.F) {
	f.Add([]byte{0, 0, 0, 0, 1, 'x'})
	f.Fuzz(func(t *testing.T, data []byte) {
		msg, comp, err := ReadMessage(bytes.NewReader(data), 64)
		if err != nil {
			return
		}
		// Прочитанный кадр записывается обратно в те же байты.
		var buf bytes.Buffer
		if err := WriteMessage(&buf, msg, comp); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(buf.Bytes(), data[:buf.Len()]) {
			t.Fatalf("% x → % x", data, buf.Bytes())
		}
	})
}
