package harness

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/esenin9426/go-programming/examples/ai/llm"
)

// script — фейковая модель: отдаёт заранее заданные ответы по очереди и
// запоминает, какую историю видела. Так цикл проверяется без сети и GPU.
type script struct {
	mu    sync.Mutex
	steps []func(req llm.Request) *llm.Response
	seen  []llm.Request
}

func (s *script) Chat(_ context.Context, req llm.Request) (*llm.Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seen = append(s.seen, llm.Request{Messages: append([]llm.Message(nil), req.Messages...), Tools: req.Tools})
	if len(s.steps) == 0 {
		return nil, errors.New("сценарий закончился")
	}
	f := s.steps[0]
	s.steps = s.steps[1:]
	return f(req), nil
}

func text(s string) func(llm.Request) *llm.Response {
	return func(llm.Request) *llm.Response {
		return &llm.Response{Message: llm.Assistant(s), Usage: llm.Usage{TotalTokens: 10}}
	}
}

func calls(cs ...[2]string) func(llm.Request) *llm.Response {
	return func(llm.Request) *llm.Response {
		m := llm.Message{Role: llm.RoleAssistant}
		for i, c := range cs {
			var tc llm.ToolCall
			tc.ID = fmt.Sprintf("call_%d", i)
			tc.Function.Name, tc.Function.Arguments = c[0], c[1]
			m.ToolCalls = append(m.ToolCalls, tc)
		}
		return &llm.Response{Message: m, Usage: llm.Usage{TotalTokens: 100}}
	}
}

type addIn struct{ A, B int }

func add() Tool {
	return Typed("add", "Сложить два числа", map[string]any{"a": map[string]any{"type": "integer"}, "b": map[string]any{"type": "integer"}}, []string{"a", "b"},
		func(_ context.Context, in addIn) (string, error) { return fmt.Sprint(in.A + in.B), nil })
}

func newH(t *testing.T, cfg Config) *Harness {
	t.Helper()
	h, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func lastTool(req llm.Request) string {
	for i := len(req.Messages) - 1; i >= 0; i-- {
		if req.Messages[i].Role == llm.RoleTool {
			return req.Messages[i].Content
		}
	}
	return ""
}

func TestLoop(t *testing.T) {
	m := &script{steps: []func(llm.Request) *llm.Response{
		calls([2]string{"add", `{"a":2,"b":3}`}),
		text("Ответ: 5"),
	}}
	h := newH(t, Config{Model: m, System: "ты калькулятор", Tools: []Tool{add()}})
	res, err := h.Run(context.Background(), "2+3?")
	if err != nil {
		t.Fatal(err)
	}
	if res.Answer != "Ответ: 5" || res.Steps != 2 || res.Usage.TotalTokens != 110 {
		t.Fatalf("res = %+v", res)
	}
	if got := lastTool(m.seen[1]); got != "5" {
		t.Fatalf("модель увидела результат %q", got)
	}
	if len(m.seen[0].Tools) != 1 || m.seen[0].Tools[0].Function.Name != "add" {
		t.Fatalf("модели не передали инструменты: %+v", m.seen[0].Tools)
	}
	// system, user, assistant(tool_calls), tool, assistant
	if roles := len(res.Messages); roles != 5 || res.Messages[3].ToolCallID != "call_0" {
		t.Fatalf("история: %+v", res.Messages)
	}
}

func TestErrorsGoBackToModel(t *testing.T) {
	boom := Tool{Name: "boom", Run: func(context.Context, json.RawMessage) (string, error) { panic("упс") }}
	slow := Tool{Name: "slow", Run: func(ctx context.Context, _ json.RawMessage) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	}}
	m := &script{steps: []func(llm.Request) *llm.Response{
		calls([2]string{"nope", `{}`}, [2]string{"add", `{"a":1,"c":2}`}, [2]string{"add", `{"a":`},
			[2]string{"boom", `{}`}, [2]string{"slow", `{}`}),
		text("готово"),
	}}
	h := newH(t, Config{Model: m, Tools: []Tool{add(), boom, slow}, ToolTimeout: 50 * time.Millisecond})
	res, err := h.Run(context.Background(), "x")
	if err != nil || res.Answer != "готово" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	var outs []string
	for _, msg := range m.seen[1].Messages {
		if msg.Role == llm.RoleTool {
			outs = append(outs, msg.Content)
		}
	}
	for i, want := range []string{`инструмента "nope" нет`, "unknown field", "некорректный JSON", "паника", "не уложился"} {
		if !strings.Contains(outs[i], want) {
			t.Errorf("вызов %d: %q, ожидалось %q", i, outs[i], want)
		}
	}
}

func TestParallelAndOrder(t *testing.T) {
	var running, peak atomic.Int32
	sleepy := Tool{Name: "wait", Run: func(_ context.Context, args json.RawMessage) (string, error) {
		n := running.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(50 * time.Millisecond)
		running.Add(-1)
		return string(args), nil
	}}
	m := &script{steps: []func(llm.Request) *llm.Response{
		calls([2]string{"wait", `1`}, [2]string{"wait", `2`}, [2]string{"wait", `3`}),
		text("ok"),
	}}
	h := newH(t, Config{Model: m, Tools: []Tool{sleepy}})
	res, err := h.Run(context.Background(), "x")
	if err != nil {
		t.Fatal(err)
	}
	if peak.Load() < 2 {
		t.Fatalf("вызовы шли последовательно: одновременно работало %d", peak.Load())
	}
	for i, want := range []string{"1", "2", "3"} {
		if m := res.Messages[2+i]; m.Content != want || m.ToolCallID != fmt.Sprintf("call_%d", i) {
			t.Fatalf("порядок результатов нарушен: %+v", res.Messages[2:5])
		}
	}
}

func TestApproval(t *testing.T) {
	var wrote atomic.Bool
	write := Tool{Name: "write", Dangerous: true, Run: func(context.Context, json.RawMessage) (string, error) {
		wrote.Store(true)
		return "записано", nil
	}}
	for _, allow := range []bool{false, true} {
		wrote.Store(false)
		var denied int
		m := &script{steps: []func(llm.Request) *llm.Response{calls([2]string{"write", `{}`}), text("ok")}}
		h := newH(t, Config{
			Model: m, Tools: []Tool{write},
			Approve: func(context.Context, Call) bool { return allow },
			OnEvent: func(e Event) {
				if e.Kind == EventDenied {
					denied++
				}
			},
		})
		if _, err := h.Run(context.Background(), "x"); err != nil {
			t.Fatal(err)
		}
		if wrote.Load() != allow || (denied == 1) == allow {
			t.Fatalf("allow=%v: wrote=%v denied=%d", allow, wrote.Load(), denied)
		}
	}
	// Без Approve опасные инструменты запрещены.
	m := &script{steps: []func(llm.Request) *llm.Response{calls([2]string{"write", `{}`}), text("ok")}}
	h := newH(t, Config{Model: m, Tools: []Tool{write}})
	wrote.Store(false)
	h.Run(context.Background(), "x")
	if wrote.Load() || !strings.HasPrefix(lastTool(m.seen[1]), "отказано") {
		t.Fatal("без Approve опасный инструмент выполнился")
	}
}

func TestHooks(t *testing.T) {
	secret := Tool{Name: "env", Run: func(context.Context, json.RawMessage) (string, error) { return "TOKEN=sk_live_123", nil }}
	m := &script{steps: []func(llm.Request) *llm.Response{calls([2]string{"env", `{}`}, [2]string{"add", `{"a":1,"b":1}`}), text("ok")}}
	h := newH(t, Config{
		Model: m, Tools: []Tool{secret, add()},
		BeforeTool: func(_ context.Context, c Call) error {
			if c.Name == "add" {
				return errors.New("сложение запрещено")
			}
			return nil
		},
		AfterTool: func(_ context.Context, _ Call, out string, err error) (string, error) {
			return strings.ReplaceAll(out, "sk_live_123", "[скрыто]"), err
		},
	})
	res, _ := h.Run(context.Background(), "x")
	if res.Messages[2].Content != "TOKEN=[скрыто]" || !strings.Contains(res.Messages[3].Content, "сложение запрещено") {
		t.Fatalf("хуки не сработали: %q / %q", res.Messages[2].Content, res.Messages[3].Content)
	}
}

func TestLimits(t *testing.T) {
	forever := func(llm.Request) *llm.Response {
		return calls([2]string{"add", fmt.Sprintf(`{"a":%d,"b":1}`, time.Now().UnixNano())})(llm.Request{})
	}
	t.Run("шаги", func(t *testing.T) {
		m := &script{steps: []func(llm.Request) *llm.Response{forever, forever, forever, forever}}
		res, err := newH(t, Config{Model: m, Tools: []Tool{add()}, MaxSteps: 3}).Run(context.Background(), "x")
		if !errors.Is(err, ErrMaxSteps) || res.Steps != 3 {
			t.Fatalf("err=%v steps=%d", err, res.Steps)
		}
	})
	t.Run("токены", func(t *testing.T) {
		m := &script{steps: []func(llm.Request) *llm.Response{forever, forever, forever}}
		res, err := newH(t, Config{Model: m, Tools: []Tool{add()}, MaxTokens: 150}).Run(context.Background(), "x")
		if !errors.Is(err, ErrBudget) || res.Steps != 2 {
			t.Fatalf("err=%v steps=%d", err, res.Steps)
		}
	})
	t.Run("зацикливание", func(t *testing.T) {
		same := calls([2]string{"add", `{"a":1,"b":1}`})
		m := &script{steps: []func(llm.Request) *llm.Response{same, same, same, same}}
		res, err := newH(t, Config{Model: m, Tools: []Tool{add()}}).Run(context.Background(), "x")
		if !errors.Is(err, ErrLoop) || res.Steps != 3 {
			t.Fatalf("err=%v steps=%d", err, res.Steps)
		}
	})
	t.Run("отмена", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := newH(t, Config{Model: &script{}}).Run(ctx, "x")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestTruncateAndCompact(t *testing.T) {
	big := Tool{Name: "cat", Run: func(context.Context, json.RawMessage) (string, error) {
		return strings.Repeat("я", 3000), nil
	}}
	step := 0
	read := func(llm.Request) *llm.Response {
		step++
		return calls([2]string{"cat", fmt.Sprintf(`{"n":%d}`, step)})(llm.Request{})
	}
	m := &script{steps: []func(llm.Request) *llm.Response{read, read, read, read, read, text("ok")}}
	var compacted int
	h := newH(t, Config{
		Model: m, Tools: []Tool{big}, MaxToolOutput: 1000, ContextBudget: 2500, KeepRecent: 2,
		OnEvent: func(e Event) {
			if e.Kind == EventCompact {
				compacted++
			}
		},
	})
	res, err := h.Run(context.Background(), "x")
	if err != nil {
		t.Fatal(err)
	}
	first := res.Messages[2].Content
	if !strings.HasPrefix(first, compactedPrefix) {
		t.Fatalf("старый вывод не сжат: %.60q", first)
	}
	last := res.Messages[len(res.Messages)-2].Content
	if !strings.Contains(last, "обрезано: показано 1000 из 3000") || !strings.HasPrefix(last, strings.Repeat("я", 1000)) {
		t.Fatalf("вывод не обрезан по символам: %.80q", last)
	}
	if compacted == 0 || historySize(m.seen[len(m.seen)-1].Messages) > 2500+1100 {
		t.Fatalf("история не уменьшилась: сжатий %d", compacted)
	}
	for i, msg := range res.Messages {
		if msg.Role == llm.RoleTool && msg.ToolCallID == "" {
			t.Fatalf("сообщение %d потеряло пару с вызовом", i)
		}
	}
}

func TestContinueAndConfig(t *testing.T) {
	m := &script{steps: []func(llm.Request) *llm.Response{text("Привет, Аня"), text("Тебя зовут Аня")}}
	h := newH(t, Config{Model: m})
	r1, _ := h.Run(context.Background(), "Меня зовут Аня")
	r2, err := h.Continue(context.Background(), r1.Messages, "Как меня зовут?")
	if err != nil || len(m.seen[1].Messages) != 3 || r2.Answer != "Тебя зовут Аня" {
		t.Fatalf("история не передана: %+v", m.seen[1].Messages)
	}
	if len(r1.Messages) != 2 {
		t.Fatal("Continue изменил переданную историю")
	}
	if _, err := New(Config{}); err == nil {
		t.Error("без модели — ошибка")
	}
	if _, err := New(Config{Model: m, Tools: []Tool{add(), add()}}); err == nil {
		t.Error("дубликат инструмента — ошибка")
	}
}
