// Package chunker — практическая задача для RAG: нарезка текста на чанки.
//
// Условие: разбить текст на куски не длиннее size слов с перекрытием overlap
// слов (перекрытие сохраняет контекст на границах). Учитывать Unicode:
// русский текст в UTF-8 — несколько байт на букву, поэтому работаем
// с []rune / strings.Fields, а не с байтами.
package chunker

import (
	"errors"
	"strings"
)

func Split(text string, size, overlap int) ([]string, error) {
	if size <= 0 || overlap < 0 || overlap >= size {
		return nil, errors.New("need size > 0 and 0 <= overlap < size")
	}
	words := strings.Fields(text)
	var chunks []string
	step := size - overlap
	for start := 0; start < len(words); start += step {
		end := min(start+size, len(words))
		chunks = append(chunks, strings.Join(words[start:end], " "))
		if end == len(words) {
			break
		}
	}
	return chunks, nil
}

// Truncate обрезает строку до n символов (рун), не ломая UTF-8.
func Truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
