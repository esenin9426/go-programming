// Package debounce — «устранение дребезга»: функция вызывается один раз,
// когда поток событий затих на заданное время. Так сохраняют настройки после
// последнего изменения, перестраивают поисковый индекс после серии правок,
// отправляют одно уведомление вместо сотни.
//
// Код с таймерами — классический источник медленных и нестабильных тестов:
// time.Sleep(150*time.Millisecond) в тесте то не хватает на загруженном CI,
// то тратит секунды впустую. Тесты здесь используют testing/synctest: время
// внутри пузыря фальшивое, а synctest.Wait дожидается, пока все горутины
// заблокируются, поэтому проверки детерминированы и мгновенны.
package debounce

import (
	"sync"
	"time"
)

type Debouncer struct {
	mu      sync.Mutex
	delay   time.Duration
	fn      func()
	timer   *time.Timer
	stopped bool
}

// New создаёт Debouncer: fn вызывается в отдельной горутине через delay
// после последнего Trigger.
func New(delay time.Duration, fn func()) *Debouncer {
	return &Debouncer{delay: delay, fn: fn}
}

// Trigger откладывает вызов: каждый новый Trigger начинает ожидание заново.
func (d *Debouncer) Trigger() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.stopped {
		return
	}
	if d.timer != nil {
		d.timer.Stop()
	}
	d.timer = time.AfterFunc(d.delay, d.fn)
}

// Flush выполняет отложенный вызов немедленно, если он запланирован.
// Нужно при завершении программы: последние изменения не должны потеряться.
func (d *Debouncer) Flush() {
	d.mu.Lock()
	pending := d.timer != nil && d.timer.Stop()
	d.timer = nil
	d.mu.Unlock()
	if pending {
		d.fn()
	}
}

// Stop отменяет отложенный вызов; последующие Trigger игнорируются.
func (d *Debouncer) Stop() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.stopped = true
	if d.timer != nil {
		d.timer.Stop()
	}
}
