// Package printinorder — LeetCode 1114. Print in Order.
//
// Три горутины вызывают First, Second, Third в произвольном порядке,
// но печать должна идти строго first → second → third.
package printinorder

// Foo синхронизирует вызовы двумя каналами-сигналами.
// Закрытие канала «будит» всех, кто из него читает, — идеальный одноразовый сигнал.
type Foo struct {
	firstDone, secondDone chan struct{}
}

func New() *Foo {
	return &Foo{firstDone: make(chan struct{}), secondDone: make(chan struct{})}
}

func (f *Foo) First(printFirst func()) {
	printFirst()
	close(f.firstDone)
}

func (f *Foo) Second(printSecond func()) {
	<-f.firstDone
	printSecond()
	close(f.secondDone)
}

func (f *Foo) Third(printThird func()) {
	<-f.secondDone
	printThird()
}
