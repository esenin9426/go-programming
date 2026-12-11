// Package tooldispatch — практическая задача: реестр инструментов для LLM-агента.
//
// Модель присылает вызов инструмента как имя + JSON-аргументы. Нужно:
// описать инструмент типизированной функцией, автоматически декодировать
// аргументы, вызывать с таймаутом и возвращать результат строкой (JSON).
package tooldispatch

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

// Tool — то, что мы показываем модели (имя, описание, JSON-схема) + обработчик.
type Tool struct {
	Name        string
	Description string
	Schema      map[string]any
	call        func(ctx context.Context, raw json.RawMessage) (any, error)
}

// NewTool строит Tool из типизированной функции: дженерик In — структура аргументов.
func NewTool[In, Out any](name, desc string, schema map[string]any, fn func(context.Context, In) (Out, error)) Tool {
	return Tool{
		Name: name, Description: desc, Schema: schema,
		call: func(ctx context.Context, raw json.RawMessage) (any, error) {
			var in In
			if err := json.Unmarshal(raw, &in); err != nil {
				return nil, fmt.Errorf("bad arguments for %s: %w", name, err)
			}
			return fn(ctx, in)
		},
	}
}

type Registry struct {
	tools   map[string]Tool
	timeout time.Duration
}

func NewRegistry(timeout time.Duration, tools ...Tool) *Registry {
	r := &Registry{tools: make(map[string]Tool), timeout: timeout}
	for _, t := range tools {
		r.tools[t.Name] = t
	}
	return r
}

// Names — отсортированный список, удобно для логов и тестов.
func (r *Registry) Names() []string {
	out := make([]string, 0, len(r.tools))
	for n := range r.tools {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Tools возвращает инструменты в порядке Names().
func (r *Registry) Tools() []Tool {
	out := make([]Tool, 0, len(r.tools))
	for _, n := range r.Names() {
		out = append(out, r.tools[n])
	}
	return out
}

// Call выполняет инструмент. Ошибку инструмента возвращаем модели как
// текст (isError=true), чтобы она могла исправиться, а не роняем агента.
func (r *Registry) Call(ctx context.Context, name string, args json.RawMessage) (result string, isError bool) {
	t, ok := r.tools[name]
	if !ok {
		return fmt.Sprintf("unknown tool %q", name), true
	}
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	type outcome struct {
		v   any
		err error
	}
	done := make(chan outcome, 1) // буфер 1: горутина не зависнет, если мы ушли по таймауту
	go func() {
		v, err := t.call(ctx, args)
		done <- outcome{v, err}
	}()
	select {
	case <-ctx.Done():
		return "tool timed out: " + ctx.Err().Error(), true
	case o := <-done:
		if o.err != nil {
			return o.err.Error(), true
		}
		b, err := json.Marshal(o.v)
		if err != nil {
			return err.Error(), true
		}
		return string(b), false
	}
}
