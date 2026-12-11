// Package fizzbuzz — LeetCode 1195. Fizz Buzz Multithreaded.
//
// Четыре горутины (Fizz, Buzz, FizzBuzz, Number) совместно печатают
// последовательность 1..n. Каждая знает, какие числа «её».
package fizzbuzz

import "sync"

type FizzBuzz struct {
	n    int
	mu   sync.Mutex
	cond *sync.Cond
	cur  int // текущее число, которое нужно напечатать
}

func New(n int) *FizzBuzz {
	fb := &FizzBuzz{n: n, cur: 1}
	fb.cond = sync.NewCond(&fb.mu)
	return fb
}

// run — общий цикл: ждём «своё» число, печатаем, сдвигаем cur, будим остальных.
func (fb *FizzBuzz) run(mine func(int) bool, print func(int)) {
	fb.mu.Lock()
	defer fb.mu.Unlock()
	for {
		for fb.cur <= fb.n && !mine(fb.cur) {
			fb.cond.Wait()
		}
		if fb.cur > fb.n {
			return
		}
		print(fb.cur)
		fb.cur++
		fb.cond.Broadcast()
	}
}

func (fb *FizzBuzz) Fizz(printFizz func()) {
	fb.run(func(i int) bool { return i%3 == 0 && i%5 != 0 }, func(int) { printFizz() })
}

func (fb *FizzBuzz) Buzz(printBuzz func()) {
	fb.run(func(i int) bool { return i%5 == 0 && i%3 != 0 }, func(int) { printBuzz() })
}

func (fb *FizzBuzz) FizzBuzz(printFizzBuzz func()) {
	fb.run(func(i int) bool { return i%15 == 0 }, func(int) { printFizzBuzz() })
}

func (fb *FizzBuzz) Number(printNumber func(int)) {
	fb.run(func(i int) bool { return i%3 != 0 && i%5 != 0 }, printNumber)
}
