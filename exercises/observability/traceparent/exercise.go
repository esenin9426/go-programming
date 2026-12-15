//go:build !solution

// Упражнение: заголовок traceparent (W3C Trace Context).
//
// Так OpenTelemetry передаёт трейс между сервисами в HTTP-заголовке и в
// метаданных gRPC:
//
//	traceparent: 00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01
//	             ^^ ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ ^^^^^^^^^^^^^^^^ ^^
//	         версия     trace-id (16 байт)       parent-id (8 байт) флаги
//
// Parse разбирает заголовок версии 00 и возвращает ErrInvalid, если:
//   - длина не 55 символов или разделители не на месте;
//   - версия не "00";
//   - в шестнадцатеричных полях есть что-то кроме 0-9 и a-f (заглавные
//     буквы запрещены спецификацией);
//   - trace-id или parent-id целиком из нулей.
//
// Sampled сообщает, установлен ли младший бит флагов (01 — трейс записывается).
// String собирает заголовок обратно.
package traceparent

import "errors"

var ErrInvalid = errors.New("traceparent: неверный заголовок")

type TraceParent struct {
	TraceID  [16]byte
	ParentID [8]byte
	Flags    byte
}

func Parse(s string) (TraceParent, error) {
	panic("TODO: реализуйте")
}

func (tp TraceParent) Sampled() bool {
	panic("TODO: реализуйте")
}

func (tp TraceParent) String() string {
	panic("TODO: реализуйте")
}
