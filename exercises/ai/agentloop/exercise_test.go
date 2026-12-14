package agentloop

import (
	"errors"
	"strings"
	"testing"
)

// scripted возвращает ответы по очереди и запоминает длину истории на каждом шаге.
func scripted(seen *[]int, replies ...Message) Model {
	return func(h []Message) (Message, error) {
		*seen = append(*seen, len(h))
		if len(replies) == 0 {
			return Message{}, errors.New("сценарий закончился")
		}
		r := replies[0]
		replies = replies[1:]
		r.Role = "assistant"
		return r, nil
	}
}

var tools = map[string]Tool{
	"echo": func(a string) (string, error) { return "эхо " + a, nil },
	"fail": func(string) (string, error) { return "", errors.New("диск переполнен") },
}

func TestAnswerWithoutTools(t *testing.T) {
	var seen []int
	ans, h, err := Run(scripted(&seen, Message{Content: "42"}), tools, "вопрос", 5)
	if err != nil || ans != "42" || len(h) != 2 || h[0].Role != "user" || h[0].Content != "вопрос" {
		t.Fatalf("ans=%q h=%+v err=%v", ans, h, err)
	}
}

func TestToolResultsInOrder(t *testing.T) {
	var seen []int
	model := scripted(&seen,
		Message{Calls: []ToolCall{{"a", "echo", `{"x":1}`}, {"b", "nope", `{}`}, {"c", "fail", `{}`}}},
		Message{Content: "готово"},
	)
	ans, h, err := Run(model, tools, "задача", 5)
	if err != nil || ans != "готово" {
		t.Fatalf("ans=%q err=%v", ans, err)
	}
	want := []Message{
		{Role: "tool", ToolCallID: "a", Content: `эхо {"x":1}`},
		{Role: "tool", ToolCallID: "b", Content: "ошибка: нет инструмента nope"},
		{Role: "tool", ToolCallID: "c", Content: "ошибка: диск переполнен"},
	}
	if len(h) != 6 {
		t.Fatalf("история из %d сообщений: %+v", len(h), h)
	}
	for i, w := range want {
		if h[2+i].Role != w.Role || h[2+i].ToolCallID != w.ToolCallID || h[2+i].Content != w.Content {
			t.Fatalf("сообщение %d = %+v, want %+v", 2+i, h[2+i], w)
		}
	}
	if seen[1] != 5 {
		t.Fatalf("на втором шаге модель должна видеть 5 сообщений, видела %d", seen[1])
	}
}

func TestMaxSteps(t *testing.T) {
	var seen []int
	loop := Message{Calls: []ToolCall{{"x", "echo", "1"}}}
	_, h, err := Run(scripted(&seen, loop, loop, loop, loop), tools, "t", 3)
	if !errors.Is(err, ErrMaxSteps) || len(seen) != 3 || len(h) != 7 {
		t.Fatalf("err=%v шагов=%d история=%d", err, len(seen), len(h))
	}
}

func TestModelError(t *testing.T) {
	var seen []int
	_, _, err := Run(scripted(&seen), tools, "t", 3)
	if err == nil || !strings.Contains(err.Error(), "сценарий закончился") {
		t.Fatalf("err=%v", err)
	}
	cause := errors.New("сеть недоступна")
	_, _, err = Run(func([]Message) (Message, error) { return Message{}, cause }, tools, "t", 3)
	if !errors.Is(err, cause) {
		t.Fatalf("ошибка модели не обёрнута через %%w: %v", err)
	}
}
