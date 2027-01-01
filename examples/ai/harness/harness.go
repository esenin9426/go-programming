// Package harness — обвязка (harness) агента: всё, что превращает модель,
// которая умеет только «предсказать следующее сообщение», в агента,
// который доводит задачу до конца.
//
// Модель в каждом шаге получает историю и решает: ответить текстом или
// попросить вызвать инструменты. Всё остальное делает harness:
//
//   - цикл «модель → инструменты → модель» до финального ответа;
//   - реестр инструментов и их выполнение: параллельно, с таймаутом,
//     с перехватом паник и обрезкой слишком длинного вывода;
//   - разрешения: опасные инструменты выполняются только после Approve;
//   - хуки до и после каждого вызова (аудит, политика, подмена результата);
//   - бюджеты: шаги, токены, время (через ctx);
//   - управление контекстом: старые выводы инструментов сжимаются,
//     когда история становится слишком длинной;
//   - обнаружение зацикливания: одинаковые вызовы подряд;
//   - события для логов и интерфейса.
//
// Пакет не зависит от провайдера: модель — это интерфейс Model, которому
// удовлетворяет *llm.Client (локальная Qwen через Ollama или любой
// OpenAI-совместимый API), а в тестах — сценарий из заранее заданных ответов.
package harness

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/esenin9426/go-programming/examples/ai/llm"
)

// Model — то, что нужно harness от модели. *llm.Client ему удовлетворяет.
type Model interface {
	Chat(ctx context.Context, req llm.Request) (*llm.Response, error)
}

// Tool — инструмент агента.
type Tool struct {
	Name        string
	Description string
	// Parameters — JSON Schema объекта аргументов (properties).
	Parameters map[string]any
	Required   []string
	// Dangerous — инструмент меняет мир (пишет файлы, отправляет запросы):
	// перед вызовом спрашивается Config.Approve.
	Dangerous bool
	Run       func(ctx context.Context, args json.RawMessage) (string, error)
}

// Call — вызов инструмента, который запросила модель.
type Call struct {
	ID   string
	Name string
	Args json.RawMessage
}

// Config — настройки harness. Нулевые значения заменяются разумными.
type Config struct {
	Model  Model
	System string
	Tools  []Tool

	// ReasoningEffort передаётся модели как есть: "none" выключает режим
	// размышлений Qwen3.5 (быстрее на слабом железе), "" — по умолчанию модели.
	ReasoningEffort string

	MaxSteps      int           // ходов модели на одну задачу; по умолчанию 20
	MaxTokens     int           // бюджет токенов на задачу; 0 — без лимита
	ToolTimeout   time.Duration // на один вызов; по умолчанию 30 с
	MaxToolOutput int           // символов вывода инструмента в истории; по умолчанию 4000
	// ContextBudget — примерный предел истории в символах. Когда он
	// превышен, выводы старых инструментов заменяются короткой пометкой.
	// По умолчанию 60 000 (~15–20 тыс. токенов).
	ContextBudget int
	// KeepRecent — сколько последних сообщений не сжимать. По умолчанию 6.
	KeepRecent int
	// MaxRepeats — сколько раз подряд модель может сделать один и тот же
	// вызов с теми же аргументами. По умолчанию 3.
	MaxRepeats int

	// Approve решает, можно ли выполнить опасный инструмент. nil — запрещено.
	Approve func(ctx context.Context, c Call) bool
	// BeforeTool может запретить вызов, вернув ошибку: модель увидит её текст.
	BeforeTool func(ctx context.Context, c Call) error
	// AfterTool может изменить результат (например, убрать секреты).
	AfterTool func(ctx context.Context, c Call, out string, err error) (string, error)
	// OnEvent получает события для логов и интерфейса. Вызывается из одной горутины.
	OnEvent func(Event)
}

// EventKind — тип события.
type EventKind string

const (
	EventModel     EventKind = "model"     // модель ответила
	EventToolStart EventKind = "tool"      // начат вызов инструмента
	EventToolEnd   EventKind = "tool_done" // вызов завершён
	EventCompact   EventKind = "compact"   // история сжата
	EventDenied    EventKind = "denied"    // вызов не разрешён
)

// Event — что произошло в цикле.
type Event struct {
	Kind  EventKind
	Step  int
	Call  *Call
	Text  string // ответ модели, результат или причина
	Error bool
}

// Result — итог задачи.
type Result struct {
	Answer   string
	Steps    int
	Usage    llm.Usage
	Messages []llm.Message // вся история: её можно сохранить и продолжить через Continue
}

var (
	ErrMaxSteps = errors.New("harness: исчерпан лимит шагов")
	ErrBudget   = errors.New("harness: исчерпан бюджет токенов")
	ErrLoop     = errors.New("harness: модель повторяет один и тот же вызов")
)

// Harness выполняет задачи. Безопасен для использования из многих горутин:
// состояние задачи живёт в Run, а не в структуре.
type Harness struct {
	cfg   Config
	tools map[string]Tool
	decls []llm.Tool
}

// New проверяет конфигурацию и заполняет значения по умолчанию.
func New(cfg Config) (*Harness, error) {
	if cfg.Model == nil {
		return nil, errors.New("harness: не задана модель")
	}
	def := func(v *int, d int) {
		if *v <= 0 {
			*v = d
		}
	}
	def(&cfg.MaxSteps, 20)
	def(&cfg.MaxToolOutput, 4000)
	def(&cfg.ContextBudget, 60_000)
	def(&cfg.KeepRecent, 6)
	def(&cfg.MaxRepeats, 3)
	if cfg.ToolTimeout <= 0 {
		cfg.ToolTimeout = 30 * time.Second
	}
	h := &Harness{cfg: cfg, tools: make(map[string]Tool, len(cfg.Tools))}
	for _, t := range cfg.Tools {
		if t.Name == "" || t.Run == nil {
			return nil, fmt.Errorf("harness: у инструмента %q нет имени или Run", t.Name)
		}
		if _, dup := h.tools[t.Name]; dup {
			return nil, fmt.Errorf("harness: инструмент %q объявлен дважды", t.Name)
		}
		h.tools[t.Name] = t
		h.decls = append(h.decls, llm.NewTool(t.Name, t.Description, t.Parameters, t.Required...))
	}
	return h, nil
}

// Run решает задачу с чистой историей.
func (h *Harness) Run(ctx context.Context, task string) (*Result, error) {
	var msgs []llm.Message
	if h.cfg.System != "" {
		msgs = append(msgs, llm.System(h.cfg.System))
	}
	return h.Continue(ctx, msgs, task)
}

// Continue продолжает сохранённую историю новым сообщением пользователя.
// Возвращённый Result содержит историю, даже если произошла ошибка.
func (h *Harness) Continue(ctx context.Context, history []llm.Message, task string) (*Result, error) {
	res := &Result{Messages: append(append([]llm.Message(nil), history...), llm.User(task))}
	var lastSig string
	repeats := 0
	for res.Steps < h.cfg.MaxSteps {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		if h.compact(res.Messages) {
			h.emit(Event{Kind: EventCompact, Step: res.Steps, Text: "старые выводы инструментов сжаты"})
		}
		resp, err := h.cfg.Model.Chat(ctx, llm.Request{Messages: res.Messages, Tools: h.decls, ReasoningEffort: h.cfg.ReasoningEffort})
		if err != nil {
			return res, fmt.Errorf("harness: шаг %d: %w", res.Steps+1, err)
		}
		res.Steps++
		res.Usage.PromptTokens += resp.Usage.PromptTokens
		res.Usage.CompletionTokens += resp.Usage.CompletionTokens
		res.Usage.TotalTokens += resp.Usage.TotalTokens
		res.Messages = append(res.Messages, resp.Message)
		h.emit(Event{Kind: EventModel, Step: res.Steps, Text: resp.Message.Content})

		if len(resp.Message.ToolCalls) == 0 {
			res.Answer = resp.Message.Content
			return res, nil
		}
		if h.cfg.MaxTokens > 0 && res.Usage.TotalTokens >= h.cfg.MaxTokens {
			return res, ErrBudget
		}

		calls := make([]Call, len(resp.Message.ToolCalls))
		for i, tc := range resp.Message.ToolCalls {
			calls[i] = Call{ID: tc.ID, Name: tc.Function.Name, Args: json.RawMessage(tc.Function.Arguments)}
		}
		if sig := signature(calls); sig == lastSig {
			repeats++
			if repeats >= h.cfg.MaxRepeats {
				return res, ErrLoop
			}
		} else {
			lastSig, repeats = sig, 1
		}

		// Ответ на каждый вызов обязателен и в том же порядке: API отклонит
		// историю, где у tool_call нет парного сообщения role=tool.
		for i, out := range h.execute(ctx, res.Steps, calls) {
			res.Messages = append(res.Messages, llm.ToolResult(calls[i].ID, out))
		}
	}
	return res, ErrMaxSteps
}

// execute выполняет вызовы одного шага параллельно и возвращает результаты
// в исходном порядке. События отправляются из вызывающей горутины.
func (h *Harness) execute(ctx context.Context, step int, calls []Call) []string {
	outs := make([]string, len(calls))
	errs := make([]bool, len(calls))
	for i := range calls {
		h.emit(Event{Kind: EventToolStart, Step: step, Call: &calls[i]})
	}
	var wg sync.WaitGroup
	for i, c := range calls {
		wg.Go(func() { outs[i], errs[i] = h.callOne(ctx, step, c) })
	}
	wg.Wait()
	for i := range calls {
		h.emit(Event{Kind: EventToolEnd, Step: step, Call: &calls[i], Text: outs[i], Error: errs[i]})
	}
	return outs
}

// callOne превращает любой исход вызова в текст для модели. Ошибка — это не
// конец задачи: модель прочитает её и попробует иначе.
func (h *Harness) callOne(ctx context.Context, step int, c Call) (out string, isErr bool) {
	t, ok := h.tools[c.Name]
	if !ok {
		return fmt.Sprintf("ошибка: инструмента %q нет. Доступны: %s", c.Name, h.names()), true
	}
	if !json.Valid(c.Args) {
		return "ошибка: аргументы — некорректный JSON: " + string(c.Args), true
	}
	if t.Dangerous && (h.cfg.Approve == nil || !h.cfg.Approve(ctx, c)) {
		h.emit(Event{Kind: EventDenied, Step: step, Call: &c, Text: "не одобрено"})
		return "отказано: пользователь не разрешил этот вызов. Не повторяй его, предложи другой путь или спроси пользователя.", true
	}
	if h.cfg.BeforeTool != nil {
		if err := h.cfg.BeforeTool(ctx, c); err != nil {
			return "отказано политикой: " + err.Error(), true
		}
	}

	tctx, cancel := context.WithTimeout(ctx, h.cfg.ToolTimeout)
	defer cancel()
	res, err := safeRun(tctx, t, c.Args)
	if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
		err = fmt.Errorf("инструмент не уложился в %s", h.cfg.ToolTimeout)
	}
	if h.cfg.AfterTool != nil {
		res, err = h.cfg.AfterTool(ctx, c, res, err)
	}
	if err != nil {
		return truncate("ошибка: "+err.Error(), h.cfg.MaxToolOutput), true
	}
	return truncate(res, h.cfg.MaxToolOutput), false
}

// safeRun не даёт панике в инструменте уронить весь процесс.
func safeRun(ctx context.Context, t Tool, args json.RawMessage) (out string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("паника в инструменте %s: %v", t.Name, r)
		}
	}()
	return t.Run(ctx, args)
}

// compact сжимает выводы старых инструментов, если история длиннее бюджета.
// Сообщения не удаляются — только укорачиваются: пары tool_call → tool
// остаются целыми, а системный промпт и задача не трогаются.
func (h *Harness) compact(msgs []llm.Message) bool {
	if historySize(msgs) <= h.cfg.ContextBudget {
		return false
	}
	changed := false
	for i := 0; i < len(msgs)-h.cfg.KeepRecent; i++ {
		m := &msgs[i]
		if m.Role == llm.RoleTool && !strings.HasPrefix(m.Content, compactedPrefix) && len(m.Content) > 200 {
			m.Content = fmt.Sprintf("%s %d символов; при необходимости вызови инструмент снова]", compactedPrefix, utf8.RuneCountInString(m.Content))
			changed = true
			if historySize(msgs) <= h.cfg.ContextBudget {
				break
			}
		}
	}
	return changed
}

const compactedPrefix = "[вывод сжат:"

func historySize(msgs []llm.Message) int {
	n := 0
	for _, m := range msgs {
		n += utf8.RuneCountInString(m.Content)
		for _, tc := range m.ToolCalls {
			n += len(tc.Function.Arguments)
		}
	}
	return n
}

// truncate обрезает по символам, а не байтам: иначе можно разрезать букву.
func truncate(s string, limit int) string {
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	r := []rune(s)
	return string(r[:limit]) + fmt.Sprintf("\n…[обрезано: показано %d из %d символов]", limit, len(r))
}

func signature(calls []Call) string {
	var b strings.Builder
	for _, c := range calls {
		b.WriteString(c.Name)
		b.WriteByte(0)
		b.Write(c.Args)
		b.WriteByte(0)
	}
	return b.String()
}

func (h *Harness) names() string {
	names := make([]string, 0, len(h.cfg.Tools))
	for _, t := range h.cfg.Tools {
		names = append(names, t.Name)
	}
	return strings.Join(names, ", ")
}

func (h *Harness) emit(e Event) {
	if h.cfg.OnEvent != nil {
		h.cfg.OnEvent(e)
	}
}

// Typed строит инструмент из функции с типизированными аргументами:
// JSON разбирается в In строго (неизвестные поля — ошибка для модели).
func Typed[In any](name, desc string, params map[string]any, required []string, fn func(context.Context, In) (string, error)) Tool {
	return Tool{
		Name: name, Description: desc, Parameters: params, Required: required,
		Run: func(ctx context.Context, raw json.RawMessage) (string, error) {
			var in In
			dec := json.NewDecoder(strings.NewReader(string(raw)))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&in); err != nil {
				return "", fmt.Errorf("аргументы: %w", err)
			}
			return fn(ctx, in)
		},
	}
}
