//go:build !solution

// Упражнение: сердце harness — цикл агента.
//
// Run решает задачу task с помощью модели и инструментов:
//
//  1. История начинается с сообщения {Role: "user", Content: task}.
//  2. На каждом шаге модель получает всю историю и возвращает сообщение
//     с Role "assistant"; оно добавляется в историю.
//  3. Если в нём нет Calls, его Content — ответ: вернуть его и историю.
//  4. Иначе для КАЖДОГО вызова по порядку добавить сообщение
//     {Role: "tool", ToolCallID: вызов.ID, Content: результат}, где результат:
//     - вывод инструмента;
//     - "ошибка: " + текст ошибки, если инструмент вернул ошибку;
//     - "ошибка: нет инструмента <имя>", если такого инструмента нет.
//     Ошибки инструментов не останавливают цикл: модель прочитает их и исправится.
//  5. Ошибка самой модели завершает Run: верните её обёрнутой (%w).
//  6. Если модель сделала maxSteps шагов и так и не ответила — ErrMaxSteps
//     (история возвращается и в этом случае).
package agentloop

import "errors"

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
	panic("TODO: реализуйте")
}
