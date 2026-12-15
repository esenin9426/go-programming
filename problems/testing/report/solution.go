// Package report — текстовый отчёт о результатах тестов и проверка его
// golden-файлом.
//
// Golden-файл хранит эталонный вывод в testdata/. Тест сравнивает с ним
// результат, а флаг -update перезаписывает эталон:
//
//	go test ./problems/testing/report -update
//
// После -update изменения эталона видны в git diff и проходят ревью вместе
// с кодом — это и есть главная ценность подхода: вывод программы под
// контролем версий.
package report

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

type Result struct {
	Package string
	Passed  int
	Failed  int
	Skipped int
	Elapsed time.Duration
}

// Render печатает таблицу: сначала пакеты с ошибками, затем по имени;
// внизу итог. Колонки выравниваются по самому длинному имени пакета.
func Render(rs []Result) string {
	rs = slices.Clone(rs)
	slices.SortFunc(rs, func(a, b Result) int {
		if c := cmp.Compare(failed(b), failed(a)); c != 0 {
			return c
		}
		return cmp.Compare(a.Package, b.Package)
	})
	width := utf8.RuneCountInString("пакет")
	for _, r := range rs {
		width = max(width, utf8.RuneCountInString(r.Package))
	}
	var b strings.Builder
	row := func(status, name, passed, failed, skipped, elapsed string) {
		pad := strings.Repeat(" ", width-utf8.RuneCountInString(name))
		fmt.Fprintf(&b, "%-2s %s%s  %6s %6s %6s %8s\n", status, name, pad, passed, failed, skipped, elapsed)
	}
	row(" ", "пакет", "прошло", "упало", "пропущ", "время")
	var total Result
	for _, r := range rs {
		status := "✓"
		if r.Failed > 0 {
			status = "✗"
		}
		row(status, r.Package, fmt.Sprint(r.Passed), fmt.Sprint(r.Failed), fmt.Sprint(r.Skipped), r.Elapsed.Round(time.Millisecond).String())
		total.Passed += r.Passed
		total.Failed += r.Failed
		total.Skipped += r.Skipped
		total.Elapsed += r.Elapsed
	}
	row(" ", "итого", fmt.Sprint(total.Passed), fmt.Sprint(total.Failed), fmt.Sprint(total.Skipped), total.Elapsed.Round(time.Millisecond).String())
	return b.String()
}

func failed(r Result) int {
	if r.Failed > 0 {
		return 1
	}
	return 0
}
