// Чат с локальной моделью Qwen в терминале: стриминг ответа и история диалога.
//
//	ollama pull qwen3.5:2b
//	go run ./examples/ai/chat
//
// Другая модель или сервер — через переменные окружения:
//
//	LLM_MODEL=qwen3.5:9b go run ./examples/ai/chat
//	LLM_BASE_URL=http://localhost:8000/v1 LLM_MODEL=Qwen/Qwen3.5-2B go run ./examples/ai/chat   # vLLM
package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/esenin9426/go-programming/examples/ai/llm"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	client := llm.FromEnv()
	history := []llm.Message{
		llm.System("Ты опытный Go-разработчик и наставник. Всегда отвечай только на русском языке, кратко, с примерами кода."),
	}
	showThinking := os.Getenv("SHOW_THINKING") != ""
	fmt.Printf("Модель: %s (%s). Ctrl+C — выход.\n\nВы: ", client.Model, client.BaseURL)

	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		history = append(history, llm.User(in.Text()))

		req := llm.Request{Messages: history}
		if !showThinking {
			req.ReasoningEffort = "none" // Qwen3.5 по умолчанию «думает»; для чата это лишняя задержка
		}
		stream := client.ChatStream(ctx, req)

		fmt.Print("Qwen: ")
		for chunk := range stream.Chunks() {
			if chunk.Reasoning != "" {
				fmt.Print("\x1b[2m", chunk.Reasoning, "\x1b[0m") // мысли — бледным
			}
			fmt.Print(chunk.Content)
		}
		if err := stream.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "\nошибка:", err)
			history = history[:len(history)-1] // не сохраняем вопрос без ответа
		} else {
			res := stream.Response()
			history = append(history, llm.Assistant(res.Message.Content))
			fmt.Printf("\n[токены: вход %d, выход %d]\n", res.Usage.PromptTokens, res.Usage.CompletionTokens)
		}
		fmt.Print("\nВы: ")
	}
}
