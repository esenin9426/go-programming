---
title: Практикум: gRPC и Protobuf
description: Varint и zigzag из Protobuf с дифференциальным фаззингом против protowire, Encode and Decode Strings (LeetCode 271) и префикс длины, сервер инференса со всеми видами RPC и его тесты, упражнения — кадры сообщений gRPC и заголовок grpc-timeout.
---

Решения — в `problems/grpc/` и `examples/grpc/`, проверка: `go test -race ./problems/grpc/... ./examples/grpc/...`.

## Varint и zigzag

<span class="badge medium">Medium</span> · тема: **биты, формат Protobuf, дифференциальный фаззинг**

Реализуйте кодирование целых чисел Protobuf: varint (7 бит в байте, старший бит — «дальше есть ещё») и zigzag для `sint64`. Разбор должен отвергать оборванные данные и числа длиннее 64 бит.

Тест сравнивает решение с двумя эталонами — `encoding/binary` из стандартной библиотеки и `protowire` из официального пакета Protobuf — на входах, которые генерирует фаззер, включая произвольные байты для `Consume`.

<details>
<summary>Решение</summary>

@include problems/grpc/varint/solution.go

</details>

<details>
<summary>Тесты</summary>

@include problems/grpc/varint/solution_test.go

</details>

## Encode and Decode Strings

<span class="badge medium">Medium</span> [LeetCode 271. Encode and Decode Strings](https://leetcode.com/problems/encode-and-decode-strings/) · тема: **строки, префикс длины**

Закодируйте список строк в одну строку и обратно. Строки могут содержать любые символы, поэтому разделитель не работает: любой выбранный символ может встретиться внутри строки. Работает **префикс длины** — тот же приём, что в кадрах gRPC, в Protobuf (`bytes`, `string`) и в большинстве бинарных протоколов.

`FuzzDecode` проверяет обратное свойство: всё, что `Decode` принял без ошибки, кодируется обратно в ту же строку. Это ловит «лишнюю терпимость» разбора — например, длину `01` или `+1`, которую `strconv.Atoi` принимает.

<details>
<summary>Решение и тесты</summary>

@include problems/grpc/strcodec/solution.go

@include problems/grpc/strcodec/solution_test.go

</details>

## Сервер инференса

<span class="badge hard">Проект</span> · тема: **все виды RPC, ошибки, дедлайны, тесты**

Сервер из уроков целиком. Попробуйте сначала написать его по контракту из [урока про Protobuf](/grpc/protobuf/#зачем-контракт) сами, а потом сравнить.

<details>
<summary>Модели</summary>

@include examples/grpc/inference/model.go

</details>

<details>
<summary>Сервер</summary>

@include examples/grpc/inference/server.go

</details>

<details>
<summary>Тесты через bufconn</summary>

@include examples/grpc/inference/server_test.go

</details>

<details>
<summary>Клиент</summary>

@include examples/grpc/cmd/infer/main.go

</details>

Обратите внимание на тип в тестовых моделях: метод должен возвращать именно `iter.Seq2[string, error]`, а не `func(func(string, error) bool)`. Это один и тот же тип по устройству, но `iter.Seq2` — именованный тип, и для реализации интерфейса сигнатуры методов должны совпадать буквально. Первая версия тестов курса не скомпилировалась именно из-за этого.

## Упражнения

@exercise grpc/frame

@exercise grpc/timeout

В решении `timeout` есть ловушка: деление с округлением вверх `(d + unit - 1) / unit` переполняет `int64` для длительностей около `math.MaxInt64`. Первая версия эталонного решения курса на этом и упала: тест ждал `2562048H`, а получил `-9223372036854775808n`.

## Дополнительно

- **Метаданные.** Добавьте в сервер заголовок ответа `x-model` и трейлер `x-tokens`. Выведите их в клиенте через `grpc.Header` и `grpc.Trailer`.
- **Ошибки с деталями.** При пустом промпте возвращайте `errdetails.BadRequest` с именем поля через `status.WithDetails` и разберите их в клиенте.
- **Ломающее изменение.** Измените тип поля в `inference.proto`, закоммитьте в ветку и запустите `buf breaking --against '.git#branch=main'`.
- **Connect.** Поднимите тот же сервис на `connectrpc.com/connect` поверх `net/http` и вызовите его обычным `curl` с JSON.
