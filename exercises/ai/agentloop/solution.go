//go:build solution

package agentloop

import (
	"errors"
	"fmt"
)

type ToolCall struct {
	ID, Name, Args string
}

type Message struct {
	Role       string // "user", "assistant", "tool"
	Content    string
	Calls      []ToolCall // запросы модели (только у assistant)
	ToolCallID string     // на какой вызов отвечает (только у tool)
}

// Model — один шаг модели: по истории вернуть следующее сообщение.
type Model func(history []Message) (Message, error)

// Tool получает аргументы в виде JSON-строки.
type Tool func(args string) (string, error)

var ErrMaxSteps = errors.New("agentloop: исчерпан лимит шагов")

func Run(model Model, tools map[string]Tool, task string, maxSteps int) (answer string, history []Message, err error) {
	history = []Message{{Role: "user", Content: task}}
	for step := 1; step <= maxSteps; step++ {
		msg, err := model(history)
		if err != nil {
			return "", history, fmt.Errorf("agentloop: шаг %d: %w", step, err)
		}
		history = append(history, msg)
		if len(msg.Calls) == 0 {
			return msg.Content, history, nil
		}
		for _, c := range msg.Calls {
			history = append(history, Message{Role: "tool", ToolCallID: c.ID, Content: call(tools, c)})
		}
	}
	return "", history, ErrMaxSteps
}

func call(tools map[string]Tool, c ToolCall) string {
	t, ok := tools[c.Name]
	if !ok {
		return "ошибка: нет инструмента " + c.Name
	}
	out, err := t(c.Args)
	if err != nil {
		return "ошибка: " + err.Error()
	}
	return out
}
