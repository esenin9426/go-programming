//go:build solution

package frame

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
)

var (
	ErrBadFlag  = errors.New("frame: неверный флаг сжатия")
	ErrTooLarge = errors.New("frame: сообщение больше допустимого")
)

func WriteMessage(w io.Writer, msg []byte, compressed bool) error {
	if len(msg) > math.MaxUint32 {
		return ErrTooLarge
	}
	var hdr [5]byte
	if compressed {
		hdr[0] = 1
	}
	binary.BigEndian.PutUint32(hdr[1:], uint32(len(msg))) //nolint:gosec // длина проверена выше
	if _, err := w.Write(hdr[:]); err != nil {
		return err
	}
	_, err := w.Write(msg)
	return err
}

func ReadMessage(r io.Reader, maxSize int) (msg []byte, compressed bool, err error) {
	var hdr [5]byte
	// ReadFull возвращает io.EOF, если не прочитано ни байта,
	// и io.ErrUnexpectedEOF, если прочитана часть.
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return nil, false, err
	}
	switch hdr[0] {
	case 0:
	case 1:
		compressed = true
	default:
		return nil, false, ErrBadFlag
	}
	n := binary.BigEndian.Uint32(hdr[1:])
	if uint64(n) > uint64(maxSize) { //nolint:gosec // maxSize неотрицательный
		return nil, false, ErrTooLarge
	}
	msg = make([]byte, n)
	if _, err := io.ReadFull(r, msg); err != nil {
		if errors.Is(err, io.EOF) {
			err = io.ErrUnexpectedEOF // заголовок был, тело оборвалось
		}
		return nil, false, err
	}
	return msg, compressed, nil
}
