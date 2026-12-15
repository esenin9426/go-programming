// Package usage — учёт токенов по командам и моделям.
//
// В памяти — для примера и тестов. В продакшене события уходят батчами в
// ClickHouse (Batcher из модуля 5), а отчёт строится запросом к нему.
package usage

import (
	"cmp"
	"slices"
	"sync"
)

type Event struct {
	Team             string
	KeyID            string
	Model            string
	PromptTokens     int
	CompletionTokens int
}

type Row struct {
	Team             string `json:"team"`
	Model            string `json:"model"`
	Requests         int    `json:"requests"`
	PromptTokens     int    `json:"prompt_tokens"`
	CompletionTokens int    `json:"completion_tokens"`
}

type Recorder struct {
	mu   sync.Mutex
	rows map[[2]string]*Row
}

func NewRecorder() *Recorder { return &Recorder{rows: map[[2]string]*Row{}} }

func (r *Recorder) Record(e Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := [2]string{e.Team, e.Model}
	row, ok := r.rows[k]
	if !ok {
		row = &Row{Team: e.Team, Model: e.Model}
		r.rows[k] = row
	}
	row.Requests++
	row.PromptTokens += e.PromptTokens
	row.CompletionTokens += e.CompletionTokens
}

// Team возвращает строки одной команды: чужие расходы не видны.
func (r *Recorder) Team(team string) []Row {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []Row{}
	for _, row := range r.rows {
		if row.Team == team {
			out = append(out, *row)
		}
	}
	slices.SortFunc(out, func(a, b Row) int { return cmp.Compare(a.Model, b.Model) })
	return out
}
