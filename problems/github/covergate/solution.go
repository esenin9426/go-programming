// Package covergate — проверка покрытия тестами в CI.
//
// `go test -coverprofile=cover.out ./...` пишет профиль:
//
//	mode: atomic
//	github.com/you/app/note/service.go:23.50,25.16 2 1
//	файл:начало,конец  число_операторов  сколько_раз_выполнен
//
// Покрытие — доля операторов, выполненных хотя бы раз. Один и тот же блок
// может встретиться несколько раз (при -coverpkg из разных тестовых
// бинарников) — тогда он покрыт, если покрыт хотя бы в одной записи.
//
// Check считает общий процент и процент по пакетам и возвращает ошибку,
// если общий ниже порога, — шаг CI падает и PR нельзя слить.
package covergate

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"path"
	"slices"
	"strconv"
	"strings"
)

type Package struct {
	Path            string
	Statements, Hit int
}

func (p Package) Percent() float64 {
	if p.Statements == 0 {
		return 100
	}
	return 100 * float64(p.Hit) / float64(p.Statements)
}

type block struct {
	stmts int
	hit   bool
}

// Parse читает профиль покрытия и возвращает итог и разбивку по пакетам.
func Parse(r io.Reader) (total Package, pkgs []Package, err error) {
	blocks := map[string]*block{} // «файл:позиция» → блок
	sc := bufio.NewScanner(r)
	first := true
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if first {
			first = false
			if !strings.HasPrefix(line, "mode: ") {
				return total, nil, fmt.Errorf("covergate: нет строки mode")
			}
			continue
		}
		if line == "" {
			continue
		}
		// "файл:позиция число_операторов счётчик"
		f := strings.Fields(line)
		if len(f) != 3 {
			return total, nil, fmt.Errorf("covergate: некорректная строка %q", line)
		}
		stmts, err1 := strconv.Atoi(f[1])
		count, err2 := strconv.Atoi(f[2])
		if err1 != nil || err2 != nil {
			return total, nil, fmt.Errorf("covergate: некорректная строка %q", line)
		}
		b := blocks[f[0]]
		if b == nil {
			b = &block{stmts: stmts}
			blocks[f[0]] = b
		}
		b.hit = b.hit || count > 0
	}
	if err := sc.Err(); err != nil {
		return total, nil, err
	}
	byPkg := map[string]*Package{}
	for key, b := range blocks {
		file, _, _ := strings.Cut(key, ":")
		dir := path.Dir(file)
		p := byPkg[dir]
		if p == nil {
			p = &Package{Path: dir}
			byPkg[dir] = p
		}
		p.Statements += b.stmts
		total.Statements += b.stmts
		if b.hit {
			p.Hit += b.stmts
			total.Hit += b.stmts
		}
	}
	for _, p := range byPkg {
		pkgs = append(pkgs, *p)
	}
	slices.SortFunc(pkgs, func(a, b Package) int { return cmp.Compare(a.Path, b.Path) })
	total.Path = "total"
	return total, pkgs, nil
}

// Check возвращает ошибку, если общее покрытие ниже min процентов.
func Check(r io.Reader, min float64) (Package, []Package, error) {
	total, pkgs, err := Parse(r)
	if err != nil {
		return total, pkgs, err
	}
	if total.Percent() < min {
		return total, pkgs, fmt.Errorf("покрытие %.1f%% ниже порога %.1f%%", total.Percent(), min)
	}
	return total, pkgs, nil
}
