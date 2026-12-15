---
title: Фейки, стабы и моки
description: Как подменять зависимости в тестах Go — интерфейсы у потребителя, функции как зависимости, фейк против мока, внешние HTTP API через httptest.Server и RoundTripper, файловые системы в памяти fstest.MapFS, iotest для ошибок чтения, сравнение через go-cmp, генераторы моков gomock и mockery.
---

## Подменять можно только параметры

В Java и Python мок подменяет класс или модуль во время выполнения (Mockito, `unittest.mock.patch`). В Go так нельзя: вызов `db.Query` или `http.Get` намертво связан при компиляции. Подменить можно только то, что код **получает извне**: интерфейс, функцию, значение в структуре.

Это не ограничение, а подсказка по дизайну. Код, который трудно протестировать в Go, обычно и устроен плохо: сам создаёт соединения, читает глобальные переменные, вызывает `time.Now()` в глубине логики.

```go
// плохо: зависимость спрятана внутри
func (s *Service) Notify(userID int64) error {
	u, err := postgres.GetUser(userID)   // как подменить?
	...
	return smtp.Send(u.Email, "...")     // письма в тестах полетят по-настоящему
}

// хорошо: зависимости — поля, объявленные интерфейсами у потребителя
type UserGetter interface {
	GetUser(ctx context.Context, id int64) (User, error)
}
type Mailer interface {
	Send(ctx context.Context, to, body string) error
}
type Service struct {
	Users  UserGetter
	Mailer Mailer
	Now    func() time.Time
}
```

Интерфейс объявлен **там, где используется**, и содержит только нужные методы. Подробно об этом — в [уроке про DI](/patterns/di/).

## Виды заменителей

| Вид | Что делает | Пример |
|---|---|---|
| **Стаб** | возвращает заданный ответ | `GetUser` всегда отдаёт Аню |
| **Фейк** | рабочая упрощённая реализация | хранилище на `map` вместо Postgres |
| **Шпион** | запоминает вызовы для проверки | `Mailer`, который складывает письма в срез |
| **Мок** | заранее ожидает конкретные вызовы и падает при других | «`Send` будет вызван ровно раз с таким адресом» |

В Go-сообществе предпочитают **фейки и шпионы, написанные руками**. Они проверяют результат («письмо отправлено Ане»), а не последовательность вызовов. Тест с моками часто ломается при рефакторинге, хотя поведение не изменилось.

```go
type fakeUsers map[int64]User

func (f fakeUsers) GetUser(_ context.Context, id int64) (User, error) {
	u, ok := f[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

type spyMailer struct {
	mu   sync.Mutex
	sent []string
	err  error // чтобы проверить обработку ошибки
}

func (m *spyMailer) Send(_ context.Context, to, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, to)
	return m.err
}

func TestNotify(t *testing.T) {
	mail := &spyMailer{}
	s := Service{Users: fakeUsers{1: {Email: "ann@example.com"}}, Mailer: mail}
	if err := s.Notify(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(mail.sent, []string{"ann@example.com"}) {
		t.Fatalf("отправлено %v", mail.sent)
	}
}
```

### Частичный фейк через встраивание

Если интерфейс большой, а тесту нужен один метод:

```go
type failingRepo struct {
	Repository // встраиваем интерфейс: остальные методы есть, но вызовут панику (nil)
}

func (failingRepo) Save(context.Context, Note) error { return errors.New("диск переполнен") }
```

Тест упадёт с паникой, если код вызовет что-то кроме `Save`, — и это правильно: тест о другом.

### Функции вместо интерфейсов

Для одной операции интерфейс избыточен. Поле-функция подменяется проще всего:

```go
type Service struct {
	Now func() time.Time // в main: time.Now; в тесте: func() time.Time { return fixed }
}
```

## Внешние HTTP API

Код, который ходит в чужой API (платёжная система, LLM, GitHub), тестируется **настоящим HTTP-сервером в памяти**:

```go
func TestWeatherClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/current" || r.URL.Query().Get("city") != "Kazan" {
			t.Errorf("неожиданный запрос %s", r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"temp_c": -7}`)
	}))
	defer srv.Close()

	c := NewWeatherClient(srv.URL, srv.Client()) // адрес — параметр клиента
	got, err := c.Current(t.Context(), "Kazan")
	...
}
```

Так проверяется весь путь: URL, заголовки, разбор JSON, обработка кодов ответа. Для ошибок сервер возвращает `500` или `429`, для таймаута — спит дольше таймаута клиента. `httptest.NewTLSServer` даёт HTTPS с доверенным для `srv.Client()` сертификатом.

Второй способ — подменить транспорт клиента, не поднимая сервер:

```go
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
	return nil, errors.New("connection reset") // сетевую ошибку сервером не изобразить
})}
```

## Файлы и потоки

- **`fstest.MapFS`** — файловая система в памяти, реализует `fs.FS`. Код, который принимает `fs.FS`, а не путь, тестируется без диска (упражнение `tools/walkfs` в [модуле 6](/tools/os/)).
- **`fstest.TestFS(fsys, "a.txt")`** проверяет, что **ваша** реализация `fs.FS` ведёт себя по контракту.
- **`iotest`** — ридеры с подвохом: `ErrReader(err)` всегда возвращает ошибку, `OneByteReader` отдаёт по одному байту (ловит код, который ждёт всё за один `Read`), `HalfReader`, `DataErrReader`, `TimeoutReader`. `iotest.TestReader` проверяет вашу реализацию `io.Reader`.
- **`bytes.Buffer`** и **`strings.Builder`** заменяют файл или сокет для записи.

## Сравнение значений: go-cmp

Для структур, срезов и map `==` не работает или не подходит. `reflect.DeepEqual` сравнивает, но не говорит, **чем** значения отличаются. [`github.com/google/go-cmp/cmp`](https://pkg.go.dev/github.com/google/go-cmp/cmp) показывает разницу:

```go
if diff := cmp.Diff(want, got); diff != "" {
	t.Errorf("Order mismatch (-want +got):\n%s", diff)
}
```

```text
  Order{
  	ID:     42,
- 	Status: "paid",
+ 	Status: "new",
  	Items:  {...},
  }
```

Опции: `cmpopts.IgnoreFields(Order{}, "CreatedAt")`, `cmpopts.EquateApproxTime(time.Second)`, `cmpopts.SortSlices(...)`, `protocmp.Transform()` для protobuf.

## testify и генераторы моков

- **[testify](/libraries/testing-libs/#testify)** — `assert.Equal`, `require.NoError`. Популярен, особенно у тех, кто пришёл из других языков. Стандартная библиотека Go его не использует, а многие команды обходятся `if` и `go-cmp`. Выберите один стиль на проект.
- **Генераторы моков** — [`go.uber.org/mock`](https://github.com/uber-go/mock) (gomock) и [`mockery`](https://github.com/vektra/mockery) создают моки из интерфейсов через `go generate`. Полезны для больших интерфейсов из чужих библиотек и когда **порядок вызовов и есть поведение** (например, «сначала списать, потом начислить»). Для остального ручной фейк короче и понятнее.

## Не мокайте то, чем не владеете

Мок базы данных проверяет, что код вызвал `Query` с такой-то строкой, но не то, что SQL правильный. Для собственного кода над базой лучше [интеграционный тест с настоящим Postgres](/testing/integration/). Моки и фейки — для **границ**, которые вы определили сами: `UserGetter`, `Mailer`, `Clock`.

## Проверьте себя

```quiz
? Почему в Go нельзя подменить функцию `postgres.GetUser` в тесте, как `mock.patch` в Python?
+ вызовы связываются при компиляции; подменить можно только то, что код получает извне: интерфейс, функцию, поле
- в Go нет пакета для моков
- можно, через `reflect`
- можно, через `init()` в тесте

? Чем фейк отличается от мока?
+ фейк — рабочая упрощённая реализация, мок заранее ожидает конкретные вызовы
- ничем
- мок быстрее
- фейк можно использовать только для баз данных

? Как проверить клиент внешнего HTTP API без интернета?
+ поднять `httptest.NewServer` и передать клиенту его адрес
+ подменить `Transport` у `http.Client`
- закомментировать сетевой код
- использовать `net.Pipe` вместо HTTP

? Что делает `iotest.OneByteReader`?
- читает файл по одному байту с диска
+ оборачивает ридер так, что каждый `Read` возвращает не больше одного байта: ловит код, который ждёт всё за один вызов
- проверяет, что файл состоит из одного байта
- возвращает ошибку после первого байта

? Зачем `cmp.Diff` вместо `reflect.DeepEqual`?
+ показывает, какие именно поля различаются
- он быстрее
- `reflect.DeepEqual` не работает со структурами
- `cmp.Diff` входит в стандартную библиотеку
```
