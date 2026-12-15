package debounce

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestDebounce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		d := New(time.Second, func() { calls.Add(1) })

		// Серия событий чаще, чем раз в секунду: вызова ещё нет.
		for range 5 {
			d.Trigger()
			time.Sleep(500 * time.Millisecond)
		}
		synctest.Wait()
		if n := calls.Load(); n != 0 {
			t.Fatalf("вызовов во время серии: %d", n)
		}

		// Тишина дольше задержки: ровно один вызов.
		time.Sleep(600 * time.Millisecond)
		synctest.Wait() // дождаться горутины time.AfterFunc
		if n := calls.Load(); n != 1 {
			t.Fatalf("после серии вызовов: %d, want 1", n)
		}

		time.Sleep(time.Hour)
		synctest.Wait()
		if n := calls.Load(); n != 1 {
			t.Fatalf("лишний вызов: %d", n)
		}
	})
}

func TestFlushAndStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		d := New(time.Minute, func() { calls.Add(1) })
		d.Flush() // нечего выполнять
		d.Trigger()
		d.Flush()
		if calls.Load() != 1 {
			t.Fatalf("Flush не вызвал fn: %d", calls.Load())
		}
		time.Sleep(2 * time.Minute)
		synctest.Wait()
		if calls.Load() != 1 {
			t.Fatal("после Flush таймер не должен сработать ещё раз")
		}

		d.Trigger()
		d.Stop()
		d.Trigger()
		time.Sleep(2 * time.Minute)
		synctest.Wait()
		if calls.Load() != 1 {
			t.Fatalf("после Stop: %d вызовов", calls.Load())
		}
	})
}
