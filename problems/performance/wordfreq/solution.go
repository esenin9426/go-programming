// Package wordfreq — подсчёт частоты слов в большом тексте: три версии,
// каждая следующая убирает узкое место, найденное профилировщиком.
//
// Похожая задача LeetCode: 192. Word Frequency (там её решают в bash).
package wordfreq

import (
	"bufio"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Naive — как написал бы новичок: прочитать всё, привести к нижнему регистру,
// разбить на слова. Три копии текста в памяти и аллокация на каждое слово.
func Naive(r io.Reader) (map[string]int, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	text := strings.ToLower(string(data))
	counts := map[string]int{}
	for _, w := range strings.FieldsFunc(text, func(c rune) bool { return !unicode.IsLetter(c) }) {
		counts[w]++
	}
	return counts, nil
}

// Streaming читает поток построчно: память не зависит от размера файла.
// Но ToLower и FieldsFunc по-прежнему создают строки на каждое слово.
func Streaming(r io.Reader) (map[string]int, error) {
	counts := map[string]int{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		line := strings.ToLower(sc.Text())
		for _, w := range strings.FieldsFunc(line, func(c rune) bool { return !unicode.IsLetter(c) }) {
			counts[w]++
		}
	}
	return counts, sc.Err()
}

// Fast — версия после профилирования (разбор шагов — в уроке про pprof):
//
//  1. map[string]*int: поиск по counts[string(word)] компилятор делает без
//     аллокации, а увеличиваем счётчик через указатель. Строка-ключ создаётся
//     только для нового слова. (Присваивание counts[string(word)] = n+1
//     аллоцирует строку каждый раз — это и показал профиль памяти.)
//  2. Быстрый путь для ASCII и кириллицы: unicode.IsLetter и unicode.ToLower
//     ищут по таблицам всех алфавитов мира и занимали больше половины CPU.
//  3. Слова вырезаются прямо из буфера Scanner в переиспользуемый буфер.
func Fast(r io.Reader) (map[string]int, error) {
	counts := make(map[string]*int, 1024)
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	word := make([]byte, 0, 64)
	flush := func() {
		if len(word) == 0 {
			return
		}
		if p, ok := counts[string(word)]; ok { // без аллокации
			*p++
		} else {
			n := 1
			counts[string(word)] = &n // аллокация только для нового слова
		}
		word = word[:0]
	}
	for sc.Scan() {
		line := sc.Bytes()
		for len(line) > 0 {
			c, size := rune(line[0]), 1
			if c >= utf8.RuneSelf {
				c, size = utf8.DecodeRune(line)
			}
			line = line[size:]
			switch {
			case 'a' <= c && c <= 'z':
				word = append(word, byte(c))
			case 'A' <= c && c <= 'Z':
				word = append(word, byte(c)+'a'-'A')
			case 'а' <= c && c <= 'я' || c == 'ё':
				word = utf8.AppendRune(word, c)
			case 'А' <= c && c <= 'Я':
				word = utf8.AppendRune(word, c+'а'-'А')
			case c == 'Ё':
				word = utf8.AppendRune(word, 'ё')
			case c >= utf8.RuneSelf && unicode.IsLetter(c): // остальные алфавиты — медленный путь
				word = utf8.AppendRune(word, unicode.ToLower(c))
			default:
				flush()
			}
		}
		flush()
	}
	out := make(map[string]int, len(counts))
	for w, p := range counts {
		out[w] = *p
	}
	return out, sc.Err()
}
