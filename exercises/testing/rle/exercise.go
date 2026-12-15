//go:build !solution

// Упражнение: кодирование длин серий (RLE) и тест «туда и обратно».
//
// Encode заменяет серии одинаковых байтов парами (длина, байт): "aaab" →
// [3 'a' 1 'b']. Длина — один байт, поэтому серия длиннее 255 разбивается
// на несколько пар. Пустой вход — пустой (или nil) выход.
//
// Decode делает обратное и возвращает ErrCorrupt, если длина входа нечётная
// или встречается пара с длиной 0.
//
// Главное свойство, которое проверяет фаззинг: Decode(Encode(x)) == x для
// ЛЮБЫХ байтов x. Запустите и его:
//
//	cd exercises && go test -fuzz FuzzRoundTrip -fuzztime 10s ./testing/rle
package rle

import "errors"

var ErrCorrupt = errors.New("rle: повреждённые данные")

func Encode(data []byte) []byte {
	panic("TODO: реализуйте")
}

func Decode(enc []byte) ([]byte, error) {
	panic("TODO: реализуйте")
}
