// Package jobgraph — LeetCode 210. Course Schedule II на примере задач CI.
//
// Задачи (jobs) GitHub Actions зависят друг от друга через `needs`:
// test и lint можно запускать параллельно, build ждёт обе, deploy ждёт
// build. Нужно найти порядок запуска «волнами»: в каждой волне задачи,
// все зависимости которых уже выполнены, — они идут одновременно. Если
// зависимости образуют цикл, порядка нет (GitHub отклонит такой workflow).
//
// Алгоритм Кана (топологическая сортировка по полустепеням захода), O(V+E).
package jobgraph

import (
	"errors"
	"fmt"
	"slices"
)

var ErrCycle = errors.New("jobgraph: циклическая зависимость")

// Waves принимает зависимости «задача → от каких задач зависит» и
// возвращает волны запуска; внутри волны имена отсортированы.
func Waves(needs map[string][]string) ([][]string, error) {
	indeg := map[string]int{}
	next := map[string][]string{} // зависимость → кто её ждёт
	for job, deps := range needs {
		if _, ok := indeg[job]; !ok {
			indeg[job] = 0
		}
		for _, d := range deps {
			if _, ok := needs[d]; !ok {
				return nil, fmt.Errorf("jobgraph: %s зависит от неизвестной задачи %s", job, d)
			}
			indeg[job]++
			next[d] = append(next[d], job)
		}
	}
	var wave []string
	for job, n := range indeg {
		if n == 0 {
			wave = append(wave, job)
		}
	}
	var out [][]string
	done := 0
	for len(wave) > 0 {
		slices.Sort(wave)
		out = append(out, wave)
		done += len(wave)
		var nw []string
		for _, j := range wave {
			for _, k := range next[j] {
				if indeg[k]--; indeg[k] == 0 {
					nw = append(nw, k)
				}
			}
		}
		wave = nw
	}
	if done != len(indeg) {
		return nil, ErrCycle
	}
	return out, nil
}

// FindOrder — формат LeetCode 210: курсы 0..n-1, prerequisites[i] = [курс, требуемый].
func FindOrder(n int, prerequisites [][]int) []int {
	needs := make(map[string][]string, n)
	for i := range n {
		needs[fmt.Sprint(i)] = nil
	}
	for _, p := range prerequisites {
		c := fmt.Sprint(p[0])
		needs[c] = append(needs[c], fmt.Sprint(p[1]))
	}
	waves, err := Waves(needs)
	if err != nil {
		return []int{}
	}
	var order []int
	for _, w := range waves {
		for _, s := range w {
			var x int
			fmt.Sscan(s, &x)
			order = append(order, x)
		}
	}
	return order
}
