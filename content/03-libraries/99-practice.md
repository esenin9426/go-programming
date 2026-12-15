---
title: Практикум: библиотеки
description: TinyURL, Underground System и REST-сервис сокращения ссылок на net/http с тестами на httptest.
---

## Encode and Decode TinyURL

<span class="badge medium">Medium</span> [LeetCode 535. Encode and Decode TinyURL](https://leetcode.com/problems/encode-and-decode-tinyurl/) · тема: **map, base62, RWMutex**

Спроектируйте `Encode(longUrl)` → короткая ссылка и `Decode(shortUrl)` → исходная. Сделайте кодек безопасным для конкурентного использования — дальше он станет ядром HTTP-сервиса.

<details>
<summary>Решение</summary>

@include problems/libraries/tinyurl/solution.go

</details>

## Design Underground System

<span class="badge medium">Medium</span> [LeetCode 1396. Design Underground System](https://leetcode.com/problems/design-underground-system/) · тема: **структуры как ключи map**

Система учёта поездок: `CheckIn(id, station, t)`, `CheckOut(id, station, t)`, `GetAverageTime(from, to)`.

<details>
<summary>Решение</summary>

@include problems/libraries/undergroundsystem/solution.go

</details>

## REST-сервис сокращения ссылок

<span class="badge medium">Практика</span> · тема: **net/http, JSON, slog, middleware, httptest**

Оберните `tinyurl.Codec` в HTTP API:

- `POST /api/links` с телом `{"url": "https://..."}` → `201` и `{"code": "...", "short": "..."}`;
- `GET /{code}` → `302` на исходный URL или `404`;
- валидация: невалидный JSON или лишние поля → `400`, не-http(s) URL → `422`, тело > 64 КБ отклоняется;
- middleware логирует метод, путь, статус и длительность через `slog`.

<details>
<summary>Решение</summary>

@include problems/libraries/shortenerhttp/server.go

@include problems/libraries/shortenerhttp/server_test.go

</details>

Этот сервис мы упакуем в Docker и развернём в Kubernetes в [модуле 11](/devops/).

## Дополнительно

| Задача | Тема |
|---|---|
| [359. Logger Rate Limiter](https://leetcode.com/problems/logger-rate-limiter/) (Premium) | map со временем — основа дедупликации логов |
| [362. Design Hit Counter](https://leetcode.com/problems/design-hit-counter/) (Premium) | скользящее окно — метрики RPS |
| [1797. Design Authentication Manager](https://leetcode.com/problems/design-authentication-manager/) | TTL токенов |
| [981. Time Based Key-Value Store](https://leetcode.com/problems/time-based-key-value-store/) | map + бинарный поиск |
| [937. Reorder Data in Log Files](https://leetcode.com/problems/reorder-data-in-log-files/) | строки, `slices.SortStableFunc` |

Практика: добавьте в сервис эндпоинт `GET /api/links/{code}/stats` со счётчиком переходов (`atomic` или мьютекс) и gRPC-версию API.
