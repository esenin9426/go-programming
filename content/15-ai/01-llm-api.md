---
title: LLM API из Go
description: Как устроен вызов LLM, токены и контекстное окно, локальные модели Qwen через Ollama, OpenAI-совместимый API, свой клиент на net/http, ошибки и повторы.
---

В этом модуле все примеры работают на **локальной модели Qwen**: без ключей, без оплаты, данные не уходят с вашей машины. Код при этом написан против **OpenAI-совместимого API**, который понимают почти все серверы моделей, поэтому тот же клиент без изменений работает с vLLM, llama.cpp и облачными провайдерами.

## Как устроен вызов модели

LLM API — это обычный HTTP-запрос: список **сообщений** с ролями (`system`, `user`, `assistant`, `tool`) и параметры генерации. В ответ приходит сгенерированное сообщение и статистика токенов.

- **Токен** — кусочек текста (часть слова). Скорость генерации, лимиты и цена в облаке считаются в токенах. Русский текст обычно занимает больше токенов, чем английский того же смысла.
- **Контекстное окно** — сколько токенов помещается во вход и выход вместе. История диалога, документы для RAG и описания инструментов расходуют окно. У локальной модели окно ещё и ограничено памятью: большой контекст требует много RAM.
- **Модель не помнит** прошлые запросы. «Память» чата — это история, которую вы каждый раз отправляете заново.
- **`max_tokens`** ограничивает длину ответа; **`finish_reason`** говорит, почему генерация остановилась: `stop` (закончила), `length` (упёрлась в лимит), `tool_calls` (просит вызвать инструмент).
- **`temperature`** управляет случайностью: 0–0,3 для извлечения фактов и ответов по документам, 0,7–1 для творческих задач.

## Локальные модели: Ollama и Qwen

[Ollama](https://ollama.com) скачивает открытые модели и запускает их как HTTP-сервер на `localhost:11434`. Он сам выбирает, что выполнять на GPU (Apple Silicon, NVIDIA, AMD), а что на CPU.

**Qwen** — семейство открытых моделей от Alibaba. Они хорошо понимают русский, умеют вызывать инструменты (tool calling) и выпускаются в размерах от телефона до сервера. В курсе используем две:

```bash
ollama pull qwen3.5:4b              # чат и агенты: ~3,3 ГБ
ollama pull qwen3-embedding:0.6b    # эмбеддинги для RAG: ~0,6 ГБ
ollama list                         # что уже скачано
ollama ps                           # что сейчас в памяти и где: GPU или CPU
```

То же можно сделать в контейнере: в `docker-compose.yml` курса есть сервис `ollama` с профилем `ai` (`docker compose --profile ai up -d ollama`). На Mac лучше ставить Ollama нативно: из контейнера он не видит GPU.

### Какую модель выбрать

| Модель | Размер | Памяти нужно | Для чего |
|---|---|---|---|
| `qwen3.5:0.8b` | 1,3 ГБ | 4 ГБ | очень слабое железо, простая классификация |
| `qwen3.5:2b` | 2,7 ГБ | 6 ГБ | ноутбук без GPU, быстрые ответы |
| **`qwen3.5:4b`** | 3,3 ГБ | 8 ГБ | **по умолчанию в курсе**: чат, инструменты, RAG |
| `qwen3.5:9b` | 6,6 ГБ | 12–16 ГБ | заметно умнее; хорошо на Apple Silicon 16 ГБ+ или GPU 8 ГБ+ |
| `qwen3.8:27b` | 17,7 ГБ | 32 ГБ+ | лучшее качество локально; нужен мощный GPU или Mac 32 ГБ+ |
| `qwen3-embedding:0.6b` | 0,6 ГБ | 2 ГБ | эмбеддинги, вектор 1024 числа, понимает русский |

Размеры — для квантизации Q4_K_M, в которой Ollama отдаёт модели по умолчанию: веса сжаты до ~4 бит, качество почти не страдает. На машине без GPU (например, Intel Mac) модель на 4B отвечает за секунды, на 9B — заметно медленнее, а 27B использовать уже некомфортно.

Сменить модель для всех примеров курса можно переменной окружения, код менять не нужно:

```bash
LLM_MODEL=qwen3.5:9b go run ./examples/ai/chat
```

### Режим размышлений (thinking)

Модели Qwen3.5 и новее умеют сначала «подумать», а потом ответить: в ответе появляется отдельное поле `reasoning` с ходом рассуждений. Это повышает качество на задачах с логикой и математикой, но добавляет секунды задержки и токены. Управляет этим параметр `reasoning_effort`: `"none"` выключает размышления, `"low"`, `"medium"`, `"high"` задают глубину. В чате и агентах курса размышления выключены, а в чате их можно включить: `SHOW_THINKING=1 go run ./examples/ai/chat`.

## OpenAI-совместимый API

У Ollama два API: собственный (`/api/chat`) и **OpenAI-совместимый** (`/v1/chat/completions`). Мы используем второй, потому что это фактический стандарт отрасли:

| Сервер | Где работает | `LLM_BASE_URL` |
|---|---|---|
| Ollama | ноутбук, сервер, Docker | `http://localhost:11434/v1` |
| llama.cpp (`llama-server`) | максимум контроля, любое железо | `http://localhost:8080/v1` |
| vLLM | продакшен на GPU, высокая пропускная способность | `http://localhost:8000/v1` |
| LM Studio | десктоп с GUI | `http://localhost:1234/v1` |
| облачные провайдеры (OpenAI, Alibaba Cloud Model Studio с Qwen, Anthropic и другие) | облако | адрес из документации провайдера + `LLM_API_KEY` |

Попробуйте запрос руками, прежде чем писать код. В VS Code откройте `examples/ai/ollama.http` (расширение REST Client) и нажмите **Send Request**:

@include examples/ai/ollama.http http

## Свой клиент на net/http

Готовые SDK есть (`github.com/openai/openai-go` работает с любым совместимым сервером), но клиент для этого API помещается в пару сотен строк, и написать его полезно: так становится понятно, что SDK делают внутри. Клиент курса лежит в `examples/ai/llm`. Вот его основа:

```go
type Client struct {
	BaseURL    string // http://localhost:11434/v1
	APIKey     string // локальным серверам не нужен
	Model      string // qwen3.5:4b
	EmbedModel string // qwen3-embedding:0.6b
	HTTP       *http.Client
}

type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	Reasoning  string     `json:"reasoning,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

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
	return &Response{Message: out.Choices[0].Message, FinishReason: out.Choices[0].FinishReason}, nil
}
```

На что обратить внимание:

- **У `http.Client` нет общего `Timeout`.** Ответ локальной модели может генерироваться минуту, а стрим идёт ещё дольше. Время ограничивают через `ctx` на уровне запроса: `context.WithTimeout(ctx, 2*time.Minute)`.
- **`omitempty` у необязательных полей.** Некоторые серверы ругаются на пустые `tools: []` или `tool_call_id: ""`.
- **Ошибка сервера — отдельный тип `*APIError`** с кодом ответа. Вызывающий проверяет его через `errors.As` и решает, повторять ли запрос.
- **Клиент проверен тестами без модели**: `httptest.NewServer` имитирует ответы сервера (`examples/ai/llm/llm_test.go`). Так тестируют любые внешние API.

Использование:

```go
client := llm.FromEnv() // LLM_BASE_URL, LLM_MODEL, LLM_EMBED_MODEL, LLM_API_KEY
res, err := client.Chat(ctx, llm.Request{
	ReasoningEffort: "none",
	Messages: []llm.Message{
		llm.System("Ты наставник по Go. Отвечай только на русском, кратко."),
		llm.User("Чем буферизованный канал отличается от небуферизованного?"),
	},
})
if err != nil {
	log.Fatal(err)
}
fmt.Println(res.Message.Content)
fmt.Println("токены:", res.Usage.PromptTokens, "+", res.Usage.CompletionTokens)
```

## Особенности маленьких локальных моделей

- **Язык ответа.** Qwen обучена на большом объёме китайского текста. Маленькие и старые версии иногда переходят на китайский посреди ответа, особенно когда контекст на другом языке. Помогает явное правило в системном промпте («Всегда отвечай только на русском языке»), низкая `temperature` и более новая или крупная модель.
- **Точность.** Модель на 4B ошибается чаще облачных. Считать и искать факты должна не она: для этого есть инструменты и RAG (следующие уроки).
- **Первый запрос медленный**: модель загружается с диска в память. Ollama держит её загруженной 5 минут после последнего запроса; дольше — через переменную `OLLAMA_KEEP_ALIVE`.
- **Параллельные запросы** к одной модели Ollama обрабатывает ограниченно (`OLLAMA_NUM_PARALLEL`), и каждый поток расходует память под свой контекст. Для продакшена с большой нагрузкой используют vLLM.

## Ошибки и повторы

Временные ошибки (сервер перегружен — 503, лимит — 429, обрыв сети) повторяют с экспоненциальной задержкой и случайным разбросом (jitter), не дольше, чем живёт `ctx`. Ошибки в самом запросе (400, 404 «модель не найдена») повторять бессмысленно.

```go
func Retry[T any](ctx context.Context, attempts int, f func(context.Context) (T, error)) (T, error) {
	var zero T
	delay := 500 * time.Millisecond
	for i := 0; ; i++ {
		v, err := f(ctx)
		if err == nil || i == attempts-1 || !temporary(err) {
			return v, err
		}
		jitter := time.Duration(rand.Int64N(int64(delay)))
		select {
		case <-time.After(delay + jitter):
			delay *= 2
		case <-ctx.Done():
			return zero, ctx.Err()
		}
	}
}

res, err := llm.Retry(ctx, 3, func(ctx context.Context) (*llm.Response, error) {
	return client.Chat(ctx, req)
})
```

Самая частая ошибка новичка — `HTTP 404: model "qwen3.5:4b" not found`: модель не скачана. Лечится `ollama pull`.

## Абстракция над провайдерами

В бизнес-логике не завязывайтесь на конкретный сервер. Объявите маленький интерфейс у потребителя:

```go
type ChatModel interface {
	Chat(ctx context.Context, req llm.Request) (*llm.Response, error)
}
```

Его реализуют `*llm.Client` (локальная Qwen или любое совместимое облако) и фейк для тестов. Так устроен шлюз в [итоговом проекте](/project/): локальная модель для разработки и приватных данных, облачная — там, где нужно максимальное качество, переключение — конфигурацией.

## Проверьте себя

```quiz
? На каком адресе по умолчанию работает OpenAI-совместимый API Ollama?
+ `http://localhost:11434/v1`
- `http://localhost:8080/api`
- `https://api.openai.com/v1`
- `http://localhost:5000`

? Зачем курс использует OpenAI-совместимый API, а не собственный API Ollama?
+ один клиент работает с Ollama, llama.cpp, vLLM и облачными провайдерами
- собственный API Ollama не поддерживает Go
- он быстрее
- только он поддерживает стриминг

? Какие ошибки при вызове модели имеет смысл повторять?
+ 429 и 5xx, а также таймауты, с экспоненциальной паузой
- 400 Bad Request
- 401 Unauthorized
- любые, без пауз
```
