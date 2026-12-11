//go:build !solution

// Упражнение: соединение чисел без лишних аллокаций.
//
// JoinInts(nums, sep) возвращает числа через разделитель: [1 -2 3], ", " →
// "1, -2, 3". Наивная версия (fmt.Sprint + strings.Join) делает аллокацию
// на каждое число. Ваша должна делать не больше 1 аллокации на вызов:
// пишите числа в один []byte через strconv.AppendInt, заранее оценив его
// размер, и превратите его в строку без копирования (unsafe.String или
// strings.Builder с Grow). Тест проверяет это через testing.AllocsPerRun.
//
// Сравните с наивной версией: go test -bench . -benchmem ./performance/joinints
package joinints

func JoinInts(nums []int, sep string) string {
	panic("TODO: реализуйте")
}
