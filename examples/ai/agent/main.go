// Агент с инструментами на локальной модели: «ручной» цикл tool calling.
//
// Модель решает, какой инструмент вызвать; мы исполняем его через реестр
// из problems/ai/tooldispatch и возвращаем результат сообщением role=tool,
// пока модель не ответит текстом (finish_reason != "tool_calls").
//
//	ollama pull qwen3.5:2b
//	go run ./examples/ai/agent "Сколько будет 17*23 и какая погода в Казани?"
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/esenin9426/go-programming/examples/ai/llm"
	"github.com/esenin9426/go-programming/problems/ai/tooldispatch"
)

type calcIn struct {
	A  float64 `json:"a"`
	B  float64 `json:"b"`
	Op string  `json:"op"`
}

type weatherIn struct {
	City string `json:"city"`
}

func registry() *tooldispatch.Registry {
	calc := tooldispatch.NewTool("calculator", "Точная арифметика над двумя числами. Используй для любых вычислений.",
		map[string]any{
			"a":  map[string]any{"type": "number"},
			"b":  map[string]any{"type": "number"},
			"op": map[string]any{"type": "string", "enum": []string{"+", "-", "*", "/"}},
		},
		func(_ context.Context, in calcIn) (float64, error) {
			switch in.Op {
			case "+":
				return in.A + in.B, nil
			case "-":
				return in.A - in.B, nil
			case "*":
				return in.A * in.B, nil
			case "/":
				if in.B == 0 {
					return 0, fmt.Errorf("деление на ноль")
				}
				return in.A / in.B, nil
			}
			return 0, fmt.Errorf("неизвестная операция %q", in.Op)
		})
	weather := tooldispatch.NewTool("get_weather", "Текущая погода в городе (демо-данные)",
		map[string]any{"city": map[string]any{"type": "string", "description": "Название города"}},
		func(_ context.Context, in weatherIn) (map[string]any, error) {
			return map[string]any{"city": in.City, "temp_c": -7, "sky": "снег"}, nil
		})
	return tooldispatch.NewRegistry(10*time.Second, calc, weather)
}

// toLLMTools превращает описания реестра в формат OpenAI-совместимого API.
func toLLMTools(tools []tooldispatch.Tool) []llm.Tool {
	out := make([]llm.Tool, 0, len(tools))
	for _, t := range tools {
		required := make([]string, 0, len(t.Schema))
		for name := range t.Schema {
			required = append(required, name)
		}
		out = append(out, llm.NewTool(t.Name, t.Description, t.Schema, required...))
	}
	return out
}

func main() {
	question := strings.Join(os.Args[1:], " ")
	if question == "" {
		question = "Сколько будет 17*23 и какая погода в Казани?"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	client := llm.FromEnv()
	reg := registry()
	tools := toLLMTools(reg.Tools())

	messages := []llm.Message{
		llm.System("Ты помощник. Для вычислений и погоды обязательно вызывай инструменты. Отвечай по-русски."),
		llm.User(question),
	}
	for step := 0; step < 10; step++ { // защита от бесконечного цикла
		res, err := client.Chat(ctx, llm.Request{Messages: messages, Tools: tools, ReasoningEffort: "none"})
		if err != nil {
			log.Fatal(err)
		}
		messages = append(messages, res.Message)

		if len(res.Message.ToolCalls) == 0 {
			fmt.Println(res.Message.Content)
			return
		}
		for _, tc := range res.Message.ToolCalls {
			out, isErr := reg.Call(ctx, tc.Function.Name, json.RawMessage(tc.Function.Arguments))
			if isErr {
				out = "ошибка: " + out // модель увидит текст ошибки и сможет исправить аргументы
			}
			fmt.Printf("→ %s(%s) = %s\n", tc.Function.Name, tc.Function.Arguments, out)
			messages = append(messages, llm.ToolResult(tc.ID, out))
		}
	}
	log.Fatal("слишком много шагов")
}
