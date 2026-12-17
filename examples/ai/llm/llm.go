// Package llm — минимальный клиент OpenAI-совместимого API (/v1/chat/completions,
// /v1/embeddings) на чистом net/http.
//
// Этот API понимают почти все серверы локальных моделей — Ollama, llama.cpp
// (llama-server), vLLM, LM Studio — и многие облачные провайдеры. Поэтому один
// клиент работает и с локальной Qwen, и с облаком: меняется только BaseURL,
// модель и ключ.
package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"maps"
	"math/rand/v2"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
)

// Значения по умолчанию: Ollama на локальной машине и маленькие модели Qwen.
const (
	DefaultBaseURL    = "http://localhost:11434/v1"
	DefaultModel      = "qwen3.5:2b"
	DefaultEmbedModel = "qwen3-embedding:0.6b"
)

// Client обращается к OpenAI-совместимому серверу.
type Client struct {
	BaseURL    string       // например http://localhost:11434/v1
	APIKey     string       // локальным серверам не нужен
	Model      string       // модель для чата
	EmbedModel string       // модель для эмбеддингов
	HTTP       *http.Client // без общего Timeout: стрим может идти долго, ограничивайте через ctx
}

// FromEnv создаёт клиента по переменным окружения LLM_BASE_URL, LLM_API_KEY,
// LLM_MODEL и LLM_EMBED_MODEL; незаданные берутся по умолчанию.
func FromEnv() *Client {
	return &Client{
		BaseURL:    env("LLM_BASE_URL", DefaultBaseURL),
		APIKey:     os.Getenv("LLM_API_KEY"),
		Model:      env("LLM_MODEL", DefaultModel),
		EmbedModel: env("LLM_EMBED_MODEL", DefaultEmbedModel),
		HTTP:       &http.Client{},
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// Роли сообщений.
const (
	RoleSystem    = "system"
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleTool      = "tool"
)

// Message — одно сообщение диалога.
type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	Reasoning  string     `json:"reasoning,omitempty"`    // «мысли» thinking-моделей (Qwen3.5, Ollama)
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`   // запросы модели вызвать инструменты
	ToolCallID string     `json:"tool_call_id,omitempty"` // для role=tool: на какой вызов это ответ
}

// System, User и Assistant — короткие конструкторы сообщений.
func System(text string) Message    { return Message{Role: RoleSystem, Content: text} }
func User(text string) Message      { return Message{Role: RoleUser, Content: text} }
func Assistant(text string) Message { return Message{Role: RoleAssistant, Content: text} }

// ToolResult — ответ инструмента на вызов id.
func ToolResult(id, content string) Message {
	return Message{Role: RoleTool, ToolCallID: id, Content: content}
}

// Tool описывает функцию, которую модель может попросить вызвать.
type Tool struct {
	Type     string       `json:"type"` // всегда "function"
	Function FunctionDecl `json:"function"`
}

// FunctionDecl — имя, описание и JSON Schema аргументов.
type FunctionDecl struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters"`
}

// NewTool собирает описание инструмента со схемой-объектом из properties.
func NewTool(name, description string, properties map[string]any, required ...string) Tool {
	schema := map[string]any{"type": "object", "properties": properties}
	if len(required) > 0 {
		schema["required"] = required
	}
	return Tool{Type: "function", Function: FunctionDecl{Name: name, Description: description, Parameters: schema}}
}

// ToolCall — запрос модели вызвать инструмент. Arguments — JSON-строка.
type ToolCall struct {
	Index    int    `json:"index,omitempty"` // номер вызова в стриме
	ID       string `json:"id,omitempty"`
	Type     string `json:"type,omitempty"`
	Function struct {
		Name      string `json:"name,omitempty"`
		Arguments string `json:"arguments,omitempty"`
	} `json:"function"`
}

// Request — параметры генерации. Model пустой — берётся Client.Model.
type Request struct {
	Model           string    `json:"model"`
	Messages        []Message `json:"messages"`
	Tools           []Tool    `json:"tools,omitempty"`
	Temperature     *float64  `json:"temperature,omitempty"`
	MaxTokens       int       `json:"max_tokens,omitempty"`
	ReasoningEffort string    `json:"reasoning_effort,omitempty"` // "none", "low", "medium", "high"
	// ResponseFormat — структурированный вывод: {"type":"json_schema","json_schema":{...}}.
	ResponseFormat map[string]any `json:"response_format,omitempty"`

	Stream        bool           `json:"stream,omitempty"`
	StreamOptions map[string]any `json:"stream_options,omitempty"`
}

// Usage — расход токенов.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// Response — полный ответ модели.
type Response struct {
	Message      Message
	FinishReason string // "stop", "length", "tool_calls"
	Usage        Usage
}

type completion struct {
	Choices []struct {
		Message      Message `json:"message"`
		Delta        Message `json:"delta"`
		FinishReason string  `json:"finish_reason"`
	} `json:"choices"`
	Usage *Usage `json:"usage"`
}

// APIError — ответ сервера с кодом не 2xx.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string { return fmt.Sprintf("llm: HTTP %d: %s", e.StatusCode, e.Body) }

// Temporary сообщает, имеет ли смысл повторить запрос.
func (e *APIError) Temporary() bool {
	return e.StatusCode == http.StatusTooManyRequests || e.StatusCode >= 500
}

// Chat отправляет запрос и ждёт полный ответ.
func (c *Client) Chat(ctx context.Context, req Request) (*Response, error) {
	req.Stream = false
	resp, err := c.post(ctx, "/chat/completions", c.fill(req))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out completion
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("llm: decode: %w", err)
	}
	if len(out.Choices) == 0 {
		return nil, errors.New("llm: пустой ответ")
	}
	r := &Response{Message: out.Choices[0].Message, FinishReason: out.Choices[0].FinishReason}
	if out.Usage != nil {
		r.Usage = *out.Usage
	}
	return r, nil
}

// Chunk — порция стрима: кусочек текста или «мыслей».
type Chunk struct {
	Content   string
	Reasoning string
}

// Stream — ответ, который приходит по частям (Server-Sent Events).
//
//	s := client.ChatStream(ctx, req)
//	for chunk := range s.Chunks() { fmt.Print(chunk.Content) }
//	if err := s.Err(); err != nil { ... }
//	final := s.Response() // собранное сообщение с tool_calls и usage
type Stream struct {
	c   *Client
	ctx context.Context
	req Request
	err error
	res Response
}

// ChatStream готовит потоковый запрос; он выполняется при обходе Chunks.
func (c *Client) ChatStream(ctx context.Context, req Request) *Stream {
	req.Stream = true
	req.StreamOptions = map[string]any{"include_usage": true}
	return &Stream{c: c, ctx: ctx, req: c.fill(req)}
}

// Err возвращает ошибку стрима после окончания обхода.
func (s *Stream) Err() error { return s.err }

// Response возвращает собранный ответ после окончания обхода.
func (s *Stream) Response() *Response { return &s.res }

// Chunks — итератор по порциям ответа (Go 1.23+). Прервать обход можно break,
// тогда соединение закроется.
func (s *Stream) Chunks() iter.Seq[Chunk] {
	return func(yield func(Chunk) bool) {
		resp, err := s.c.post(s.ctx, "/chat/completions", s.req)
		if err != nil {
			s.err = err
			return
		}
		defer resp.Body.Close()

		s.res.Message.Role = RoleAssistant
		var text, reasoning strings.Builder
		calls := map[int]*ToolCall{} // вызовы инструментов приходят кусками по index

		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 64*1024), 1<<20)
		for sc.Scan() {
			line := sc.Text()
			data, ok := strings.CutPrefix(line, "data: ")
			if !ok {
				continue // пустые строки-разделители и комментарии SSE
			}
			if data == "[DONE]" {
				break
			}
			var ev completion
			if err := json.Unmarshal([]byte(data), &ev); err != nil {
				s.err = fmt.Errorf("llm: decode chunk: %w", err)
				return
			}
			if ev.Usage != nil {
				s.res.Usage = *ev.Usage
			}
			if len(ev.Choices) == 0 {
				continue
			}
			ch := ev.Choices[0]
			if ch.FinishReason != "" {
				s.res.FinishReason = ch.FinishReason
			}
			for _, tc := range ch.Delta.ToolCalls {
				acc, ok := calls[tc.Index]
				if !ok {
					acc = &ToolCall{Index: tc.Index}
					calls[tc.Index] = acc
				}
				if tc.ID != "" {
					acc.ID = tc.ID
				}
				if tc.Type != "" {
					acc.Type = tc.Type
				}
				acc.Function.Name += tc.Function.Name
				acc.Function.Arguments += tc.Function.Arguments
			}
			d := ch.Delta
			if d.Content == "" && d.Reasoning == "" {
				continue
			}
			text.WriteString(d.Content)
			reasoning.WriteString(d.Reasoning)
			if !yield(Chunk{Content: d.Content, Reasoning: d.Reasoning}) {
				return
			}
		}
		if err := sc.Err(); err != nil {
			s.err = err
			return
		}
		s.res.Message.Content = text.String()
		s.res.Message.Reasoning = reasoning.String()
		for _, i := range slices.Sorted(maps.Keys(calls)) {
			s.res.Message.ToolCalls = append(s.res.Message.ToolCalls, *calls[i])
		}
	}
}

// Embed превращает тексты в векторы моделью EmbedModel.
func (c *Client) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	body := map[string]any{"model": c.EmbedModel, "input": texts}
	resp, err := c.post(ctx, "/embeddings", body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("llm: decode embeddings: %w", err)
	}
	if len(out.Data) != len(texts) {
		return nil, fmt.Errorf("llm: ждали %d векторов, получили %d", len(texts), len(out.Data))
	}
	vecs := make([][]float32, len(texts))
	for i, d := range out.Data {
		idx := d.Index
		if idx < 0 || idx >= len(vecs) {
			idx = i
		}
		vecs[idx] = d.Embedding
	}
	return vecs, nil
}

func (c *Client) fill(req Request) Request {
	if req.Model == "" {
		req.Model = c.Model
	}
	return req
}

func (c *Client) post(ctx context.Context, path string, body any) (*http.Response, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.BaseURL, "/")+path, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("llm: %w (запущен ли сервер на %s?)", err, c.BaseURL)
	}
	if resp.StatusCode/100 != 2 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		return nil, &APIError{StatusCode: resp.StatusCode, Body: strings.TrimSpace(string(msg))}
	}
	return resp, nil
}

// Retry повторяет f при временных ошибках (429, 5xx, обрыв сети) с
// экспоненциальной задержкой и джиттером, не дольше, чем живёт ctx.
func Retry[T any](ctx context.Context, attempts int, f func(context.Context) (T, error)) (T, error) {
	var zero T
	delay := 500 * time.Millisecond
	for i := 0; ; i++ {
		v, err := f(ctx)
		if err == nil || i == attempts-1 || !temporary(err) {
			return v, err
		}
		jitter := time.Duration(rand.Int64N(int64(delay))) //nolint:gosec // случайная пауза, а не секрет: math/rand здесь уместен
		select {
		case <-time.After(delay + jitter):
			delay *= 2
		case <-ctx.Done():
			return zero, ctx.Err()
		}
	}
}

func temporary(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Temporary()
	}
	return true // сетевые ошибки
}
