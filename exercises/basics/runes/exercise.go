//go:build !solution

// Упражнение: переворот строки с учётом Unicode.
//
// Напишите Reverse(s string) string, которая переворачивает строку по символам:
// Reverse("привет") == "тевирп", Reverse("Go!") == "!oG".
//
// Ловушка: строка в Go — это байты UTF-8, а кириллическая буква занимает 2 байта.
// Если переворачивать байты, получится мусор. Работайте с рунами (rune).
//
// Вторая функция — CountLetters(s string) int: сколько в строке символов-букв
// (любого алфавита). len(s) возвращает байты, а не символы.
package runes

func Reverse(s string) string {
	panic("TODO: реализуйте")
}

func CountLetters(s string) int {
	panic("TODO: реализуйте")
}
