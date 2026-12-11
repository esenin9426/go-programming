// Package singlecpu — LeetCode 1834. Single-Threaded CPU.
//
// Модель планировщика: из доступных задач берём с наименьшим временем
// обработки (при равенстве — с меньшим индексом). Тема куба: так же
// планировщики выбирают, какой под/задачу запускать.
package singlecpu

import (
	"container/heap"
	"sort"
)

type task struct{ enqueue, proc, idx int }

// readyQueue реализует heap.Interface — min-куча по (proc, idx).
type readyQueue []task

func (q readyQueue) Len() int { return len(q) }
func (q readyQueue) Less(i, j int) bool {
	if q[i].proc != q[j].proc {
		return q[i].proc < q[j].proc
	}
	return q[i].idx < q[j].idx
}
func (q readyQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *readyQueue) Push(x any)   { *q = append(*q, x.(task)) }
func (q *readyQueue) Pop() any {
	old := *q
	t := old[len(old)-1]
	*q = old[:len(old)-1]
	return t
}

func GetOrder(tasks [][]int) []int {
	ts := make([]task, len(tasks))
	for i, t := range tasks {
		ts[i] = task{t[0], t[1], i}
	}
	sort.Slice(ts, func(i, j int) bool { return ts[i].enqueue < ts[j].enqueue })

	var (
		q     readyQueue
		order = make([]int, 0, len(ts))
		now   = 0
		i     = 0
	)
	for len(order) < len(ts) {
		if q.Len() == 0 && now < ts[i].enqueue {
			now = ts[i].enqueue // CPU простаивает до следующей задачи
		}
		for i < len(ts) && ts[i].enqueue <= now {
			heap.Push(&q, ts[i])
			i++
		}
		t := heap.Pop(&q).(task)
		now += t.proc
		order = append(order, t.idx)
	}
	return order
}
