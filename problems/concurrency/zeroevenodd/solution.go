// Package zeroevenodd — LeetCode 1116. Print Zero Even Odd.
//
// Для n = 5 вывод: 0102030405. Три горутины: Zero, Even, Odd.
package zeroevenodd

type ZeroEvenOdd struct {
	n               int
	zero, even, odd chan struct{}
}

func New(n int) *ZeroEvenOdd {
	z := &ZeroEvenOdd{n: n, zero: make(chan struct{}, 1), even: make(chan struct{}, 1), odd: make(chan struct{}, 1)}
	z.zero <- struct{}{}
	return z
}

func (z *ZeroEvenOdd) Zero(printNumber func(int)) {
	for i := 1; i <= z.n; i++ {
		<-z.zero
		printNumber(0)
		if i%2 == 1 {
			z.odd <- struct{}{}
		} else {
			z.even <- struct{}{}
		}
	}
}

func (z *ZeroEvenOdd) Even(printNumber func(int)) {
	for i := 2; i <= z.n; i += 2 {
		<-z.even
		printNumber(i)
		z.zero <- struct{}{}
	}
}

func (z *ZeroEvenOdd) Odd(printNumber func(int)) {
	for i := 1; i <= z.n; i += 2 {
		<-z.odd
		printNumber(i)
		z.zero <- struct{}{}
	}
}
