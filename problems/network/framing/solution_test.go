package framing

import (
	"bytes"
	"errors"
	"io"
	"net"
	"testing"
	"testing/iotest"
)

func TestRoundTripOverPipe(t *testing.T) {
	client, server := net.Pipe() // настоящий net.Conn в памяти
	msgs := [][]byte{[]byte("привет"), {}, bytes.Repeat([]byte("x"), 10_000)}
	go func() {
		w := NewWriter(client)
		for _, m := range msgs {
			if err := w.WriteFrame(m); err != nil {
				t.Error(err)
			}
		}
		client.Close()
	}()
	r := NewReader(server, 1<<20)
	for i, want := range msgs {
		got, err := r.ReadFrame()
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("кадр %d: len=%d err=%v", i, len(got), err)
		}
	}
	if _, err := r.ReadFrame(); !errors.Is(err, io.EOF) {
		t.Fatalf("ждали io.EOF, получили %v", err)
	}
}

func TestOneByteReads(t *testing.T) {
	// Поток приходит по одному байту — как самый неудачный TCP. Кадры должны собраться.
	var buf bytes.Buffer
	w := NewWriter(&buf)
	w.WriteFrame([]byte("раз"))
	w.WriteFrame([]byte("два"))
	r := NewReader(iotest.OneByteReader(&buf), 100)
	for _, want := range []string{"раз", "два"} {
		got, err := r.ReadFrame()
		if err != nil || string(got) != want {
			t.Fatalf("got %q, %v", got, err)
		}
	}
}

func TestTooLargeAndTruncated(t *testing.T) {
	var buf bytes.Buffer
	NewWriter(&buf).WriteFrame(make([]byte, 101))
	if _, err := NewReader(bytes.NewReader(buf.Bytes()), 100).ReadFrame(); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("ждали ErrTooLarge, получили %v", err)
	}
	truncated := buf.Bytes()[:50]
	if _, err := NewReader(bytes.NewReader(truncated), 1000).ReadFrame(); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("ждали ErrUnexpectedEOF, получили %v", err)
	}
}
