// Package inference — gRPC-сервис инференса из модуля «gRPC и Protobuf»:
// сервер для всех четырёх видов RPC, interceptors и модели.
package inference

import (
	"context"
	"iter"
	"strings"
	"time"

	"github.com/esenin9426/go-programming/examples/ai/llm"
)

// Model генерирует ответ по токенам. Интерфейс объявлен здесь, у потребителя:
// сервер не знает, локальная это Qwen, облачная модель или фейк для тестов.
type Model interface {
	Generate(ctx context.Context, prompt string, maxTokens int) iter.Seq2[string, error]
}

// Echo — модель для примеров и тестов: повторяет слова запроса.
// Delay имитирует время генерации одного токена.
type Echo struct {
	Delay time.Duration
}

func (e Echo) Generate(ctx context.Context, prompt string, maxTokens int) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		for i, w := range strings.Fields(prompt) {
			if i == maxTokens {
				return
			}
			if e.Delay > 0 {
				t := time.NewTimer(e.Delay)
				select {
				case <-ctx.Done():
					t.Stop()
					yield("", ctx.Err())
					return
				case <-t.C:
				}
			}
			if i > 0 {
				w = " " + w
			}
			if !yield(w, nil) {
				return
			}
		}
	}
}

// LLM — настоящая модель через OpenAI-совместимый API (Ollama, vLLM, облако).
type LLM struct {
	Client *llm.Client
	System string // системная инструкция, например язык ответа
}

func (m LLM) Generate(ctx context.Context, prompt string, maxTokens int) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		msgs := []llm.Message{llm.User(prompt)}
		if m.System != "" {
			msgs = append([]llm.Message{llm.System(m.System)}, msgs...)
		}
		s := m.Client.ChatStream(ctx, llm.Request{
			Messages:  msgs,
			MaxTokens: maxTokens,
			// Qwen3.5 по умолчанию сначала «думает». На ноутбуке без GPU
			// qwen3.5:2b тратит на это минуты и тысячи токенов, а клиент
			// всё это время не видит ни одного токена ответа.
			ReasoningEffort: "none",
		})
		for chunk := range s.Chunks() {
			if chunk.Content != "" && !yield(chunk.Content, nil) {
				return
			}
		}
		if err := s.Err(); err != nil {
			yield("", err)
		}
	}
}
