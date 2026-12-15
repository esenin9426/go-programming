//go:build !solution

// Упражнение: кадры сообщений gRPC.
//
// В HTTP/2-потоке gRPC каждое Protobuf-сообщение идёт с префиксом из 5 байтов:
//
//	[0]    флаг сжатия: 0 — нет, 1 — сжато (алгоритм в заголовке grpc-encoding)
//	[1:5]  длина сообщения, uint32 big-endian
//	[5:]   само сообщение
//
// WriteMessage пишет кадр. ReadMessage читает один кадр и возвращает:
//   - io.EOF, если поток закончился ровно перед кадром (сообщений больше нет);
//   - io.ErrUnexpectedEOF, если поток оборвался посреди кадра;
//   - ErrBadFlag, если первый байт не 0 и не 1;
//   - ErrTooLarge, если длина больше maxSize. Память под такое сообщение
//     выделять нельзя: иначе клиент одним заголовком заставит сервер
//     выделить 4 ГБ (так работает MaxRecvMsgSize в grpc-go).
package frame

import (
	"errors"
	"io"
)

var (
	ErrBadFlag  = errors.New("frame: неверный флаг сжатия")
	ErrTooLarge = errors.New("frame: сообщение больше допустимого")
)

func WriteMessage(w io.Writer, msg []byte, compressed bool) error {
	panic("TODO: реализуйте")
}

func ReadMessage(r io.Reader, maxSize int) (msg []byte, compressed bool, err error) {
	panic("TODO: реализуйте")
}
