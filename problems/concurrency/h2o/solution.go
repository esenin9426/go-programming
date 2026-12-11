// Package h2o — LeetCode 1117. Building H2O.
//
// Потоки-атомы H и O приходят в случайном порядке; выпускать их нужно
// группами по три: два H и один O на каждую молекулу.
package h2o

import "sync"

// H2O: семафоры на каналах ограничивают «вход» (2 места для H, 1 для O),
// а барьер на sync.Cond ждёт, пока соберутся все три атома молекулы.
type H2O struct {
	hSlots, oSlots chan struct{}

	mu      sync.Mutex
	cond    *sync.Cond
	arrived int
	gen     int // номер текущей молекулы, защищает от «ложных» пробуждений
}

func New() *H2O {
	h := &H2O{hSlots: make(chan struct{}, 2), oSlots: make(chan struct{}, 1)}
	h.cond = sync.NewCond(&h.mu)
	return h
}

// barrier ждёт, пока в молекуле соберутся три атома, затем освобождает слоты.
func (h *H2O) barrier() {
	h.mu.Lock()
	gen := h.gen
	h.arrived++
	if h.arrived == 3 {
		h.arrived = 0
		h.gen++
		// Освобождаем места для следующей молекулы.
		<-h.hSlots
		<-h.hSlots
		<-h.oSlots
		h.cond.Broadcast()
	} else {
		for gen == h.gen {
			h.cond.Wait()
		}
	}
	h.mu.Unlock()
}

func (h *H2O) Hydrogen(releaseHydrogen func()) {
	h.hSlots <- struct{}{}
	releaseHydrogen()
	h.barrier()
}

func (h *H2O) Oxygen(releaseOxygen func()) {
	h.oSlots <- struct{}{}
	releaseOxygen()
	h.barrier()
}
