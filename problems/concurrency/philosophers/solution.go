// Package philosophers — LeetCode 1226. The Dining Philosophers.
package philosophers

import "sync"

// DiningPhilosophers: каждый берёт сначала вилку с меньшим номером.
// Единый порядок захвата ресурсов исключает циклическое ожидание → нет deadlock.
type DiningPhilosophers struct {
	forks [5]sync.Mutex
}

func (d *DiningPhilosophers) WantsToEat(
	philosopher int,
	pickLeftFork, pickRightFork, eat, putLeftFork, putRightFork func(),
) {
	left, right := philosopher, (philosopher+1)%5
	first, second := min(left, right), max(left, right)

	d.forks[first].Lock()
	d.forks[second].Lock()
	pickLeftFork()
	pickRightFork()
	eat()
	putLeftFork()
	putRightFork()
	d.forks[second].Unlock()
	d.forks[first].Unlock()
}
