// Команда covergate проверяет покрытие тестами в CI:
//
//	go test -coverprofile=cover.out ./...
//	go run ./cmd/covergate -min 60 cover.out
//
// Печатает покрытие по пакетам (самые слабые сверху) и завершается с кодом 1,
// если общее покрытие ниже порога. Логика — в problems/github/covergate.
package main

import (
	"cmp"
	"flag"
	"fmt"
	"os"
	"slices"

	"github.com/esenin9426/go-programming/problems/github/covergate"
)

func main() {
	minPct := flag.Float64("min", 0, "минимальное общее покрытие, %")
	top := flag.Int("top", 10, "сколько самых слабых пакетов показать")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "использование: covergate [-min 60] cover.out")
		os.Exit(2)
	}
	f, err := os.Open(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	defer f.Close()

	total, pkgs, err := covergate.Check(f, *minPct)
	slices.SortFunc(pkgs, func(a, b covergate.Package) int { return cmp.Compare(a.Percent(), b.Percent()) })
	for _, p := range pkgs[:min(*top, len(pkgs))] {
		fmt.Printf("%6.1f%%  %s\n", p.Percent(), p.Path)
	}
	fmt.Printf("итого: %.1f%% (%d из %d операторов), порог %.1f%%\n", total.Percent(), total.Hit, total.Statements, *minPct)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ошибка:", err)
		os.Exit(1)
	}
}
