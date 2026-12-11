// Package framing — сообщения поверх TCP-потока.
//
// TCP передаёт поток байт, а не сообщения: два Write отправителя могут прийти
// одним Read, а один Write — несколькими. Поэтому протокол сам размечает
// границы. Самый частый способ — префикс длины: 4 байта big-endian, затем тело.
//
//	┌──────────────┬───────────────────┐
//	│ длина uint32 │ тело (длина байт) │
//	└──────────────┴───────────────────┘
package framing

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// ErrTooLarge — кадр больше допустимого: защита от «пришли 4 ГБ».
var ErrTooLarge = errors.New("framing: кадр слишком большой")

// Writer пишет кадры. Не потокобезопасен: одна горутина-писатель на соединение.
type Writer struct{ w io.Writer }

func NewWriter(w io.Writer) *Writer { return &Writer{w: w} }

func (fw *Writer) WriteFrame(p []byte) error {
	if uint64(len(p)) > 0xFFFFFFFF {
		return ErrTooLarge
	}
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(p))) //nolint:gosec // длина проверена выше
	// Заголовок и тело одним Write: меньше системных вызовов и TCP-пакетов.
	buf := make([]byte, 0, 4+len(p))
	buf = append(append(buf, hdr[:]...), p...)
	_, err := fw.w.Write(buf)
	return err
}

// Reader читает кадры, отказываясь от кадров больше max байт.
type Reader struct {
	r   *bufio.Reader
	max uint32
}

func NewReader(r io.Reader, max uint32) *Reader {
	return &Reader{r: bufio.NewReader(r), max: max}
}

// ReadFrame возвращает следующий кадр. io.EOF — поток закончился ровно на
// границе кадра; io.ErrUnexpectedEOF — оборвался посередине.
func (fr *Reader) ReadFrame() ([]byte, error) {
	var hdr [4]byte
	if _, err := io.ReadFull(fr.r, hdr[:]); err != nil {
		return nil, err // EOF до первого байта заголовка — нормальное завершение
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if n > fr.max {
		return nil, fmt.Errorf("%w: %d > %d", ErrTooLarge, n, fr.max)
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(fr.r, body); err != nil {
		if errors.Is(err, io.EOF) {
			err = io.ErrUnexpectedEOF
		}
		return nil, err
	}
	return body, nil
}
