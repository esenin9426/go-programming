//go:build !solution

// Упражнение: заголовок grpc-timeout.
//
// Дедлайн клиента gRPC передаёт серверу в заголовке grpc-timeout: число из
// 1–8 цифр и единица измерения — H (часы), M (минуты), S (секунды),
// m (миллисекунды), u (микросекунды), n (наносекунды). Например "100m", "30S".
//
// EncodeTimeout выбирает самую мелкую единицу, в которой значение
// помещается в 8 цифр, и округляет ВВЕРХ: таймаут не должен стать короче.
// Неположительная длительность кодируется как "0n".
//
//	EncodeTimeout(1500 * time.Millisecond) == "1500000u"
//	EncodeTimeout(time.Hour)               == "3600000m"
//
// ParseTimeout разбирает заголовок; при ошибке формата возвращает
// ErrBadTimeout. Значение, которое не помещается в time.Duration
// (например "99999999H"), заменяется максимальной длительностью.
package timeout

import (
	"errors"
	"time"
)

var ErrBadTimeout = errors.New("timeout: неверный формат grpc-timeout")

func EncodeTimeout(d time.Duration) string {
	panic("TODO: реализуйте")
}

func ParseTimeout(s string) (time.Duration, error) {
	panic("TODO: реализуйте")
}
