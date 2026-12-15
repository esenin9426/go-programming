---
title: Практикум: безопасность
description: Design Authentication Manager (LeetCode 1797), хранение паролей с Argon2id, свой JWT и атаки на него, защита от перебора паролей, HTTP-клиент, защищённый от SSRF.
---

Решения — в `problems/security/`, проверка: `go test -race ./problems/security/...`. В каждой задаче тесты проверяют не только «работает», но и «не взламывается»: подделку подписи, `alg: none`, обход через `localhost`, раздувание памяти.

## Design Authentication Manager

<span class="badge medium">Medium</span> [LeetCode 1797. Design Authentication Manager](https://leetcode.com/problems/design-authentication-manager/) · тема: **map, время жизни токенов**

Токены живут `timeToLive` секунд, `renew` продлевает только живой токен, `countUnexpiredTokens` считает живые. Токен истекает **ровно** в момент `expires`. Отличие от версии для LeetCode: устаревшие токены удаляются, иначе память растёт без ограничений.

<details>
<summary>Решение</summary>

@include problems/security/authmanager/solution.go

</details>

## Хранение паролей с Argon2id

<span class="badge medium">Практика</span> · тема: **golang.org/x/crypto/argon2, соль, формат PHC, постоянное время**

Функции `Hash`, `Verify` и `NeedsRehash`. Хэш хранится вместе с параметрами в формате `$argon2id$v=19$m=65536,t=2,p=1$соль$хэш`, поэтому параметры можно усилить позже: старые хэши проверяются со своими, а при входе пересчитываются с новыми.

<details>
<summary>Решение</summary>

@include problems/security/password/solution.go

</details>

## Свой JWT и атаки на него

<span class="badge hard">Практика</span> · тема: **crypto/hmac, base64url, проверка claims**

Реализуйте выпуск и проверку JWT с HS256 только на стандартной библиотеке. Тесты пытаются пройти проверку с подменёнными данными, с `alg: none`, с чужим ключом, с истёкшим токеном, с токеном без срока, для другой аудитории и до начала действия.

<details>
<summary>Решение</summary>

@include problems/security/jwt/solution.go

</details>

Порядок проверок важен: сначала алгоритм и подпись, и только потом разбор данных. Разбирать JSON из неподписанных данных — лишняя поверхность атаки.

## Защита от перебора паролей

<span class="badge medium">Практика</span> · тема: **sync.Mutex, окна времени, ограничение памяти**

После `MaxFailures` неудачных попыток за `Window` вход по ключу блокируется на `Lockout`. Успешный вход сбрасывает счётчик. Атакующий не должен суметь раздуть память, перебирая миллион выдуманных логинов: тест создаёт 20 000 ключей и проверяет, что старые записи удаляются.

<details>
<summary>Решение</summary>

@include problems/security/loginguard/solution.go

</details>

На практике ключей два: логин (защита одной учётной записи) и IP (защита от перебора многих учёток с одного адреса). Блокировка только по логину позволяет атакующему заблокировать вход любому пользователю — иногда вместо полной блокировки используют растущую задержку.

## Клиент, защищённый от SSRF

<span class="badge hard">Практика</span> · тема: **net/netip, net.Dialer.Control, http.Transport**

HTTP-клиент для запросов на адреса от пользователей: отказывается подключаться к loopback, частным сетям, адресу метаданных облака `169.254.169.254`, `0.0.0.0` и сетям провайдера, в том числе после редиректа и когда имя (`localhost`) разрешается во внутренний адрес. Тест поднимает `httptest.Server` на `127.0.0.1` и проверяет, что клиент к нему не подключится.

<details>
<summary>Решение</summary>

@include problems/security/ssrf/solution.go

</details>

`netip.Addr` (Go 1.18) — значение, а не срез байт, как `net.IP`: его можно сравнивать через `==` и использовать как ключ map. Метод `Unmap` превращает IPv6-запись IPv4-адреса (`::ffff:127.0.0.1`) в обычный IPv4. Без этого такой адрес прошёл бы проверку `IsLoopback`.

## Авторизация между сервисами

<span class="badge hard">Проект</span> · тема: **RBAC, области ключей, mTLS**

Пакет `examples/security/authz` из [урока про авторизацию](/security/authorization/). Самое интересное — тест mTLS: он выпускает в памяти центр сертификации и сертификаты сервисов с идентичностями SPIFFE и проверяет, что `gateway` может вызывать сервис инференса, `indexer` — нет, а клиента без сертификата или с сертификатом от чужого CA отсекает уже TLS.

<details>
<summary>Тесты</summary>

@include examples/security/authz/authz_test.go

</details>

## Дополнительно

- [LeetCode 468. Validate IP Address](https://leetcode.com/problems/validate-ip-address/) — в [практикуме модуля 4](/network/practice/).
- Добавьте в [сервис заметок](/patterns/clean-architecture/) настоящую аутентификацию: регистрация и вход с Argon2id, `loginguard` на эндпоинт входа, сессия в cookie вместо заголовка `X-User`.
- Напишите middleware, которое добавляет заголовки безопасности (`Content-Security-Policy`, `X-Content-Type-Options`, `Referrer-Policy`, `Strict-Transport-Security`) и тест, проверяющий их наличие во всех ответах.
- Запустите `govulncheck ./...` и `golangci-lint run --enable gosec` на репозитории курса и разберите найденное.
