---
title: Практикум: сеть
description: Validate IP Address (LeetCode 468), Restore IP Addresses (LeetCode 93), протокол кадров поверх TCP, балансировщик нагрузки на атомиках.
---

Решения — в `problems/network/`, проверка: `go test -race ./problems/network/...`.

## Validate IP Address

<span class="badge medium">Medium</span> [LeetCode 468. Validate IP Address](https://leetcode.com/problems/validate-ip-address/) · тема: **разбор строк, net/netip**

Определите, является ли строка корректным IPv4 (`172.16.254.1`: четыре числа 0–255 без ведущих нулей), IPv6 (восемь групп по 1–4 шестнадцатеричные цифры) или ни тем, ни другим. На собеседовании ждут ручной разбор. В реальном коде используют `net/netip.ParseAddr`, который понимает все формы адресов, включая сокращение `::1`. Решение содержит оба варианта и **фаззинг-тест**, проверяющий, что они согласованы:

```bash
go test -fuzz=FuzzValidIPAddress -fuzztime=30s ./problems/network/validip
```

<details>
<summary>Решение</summary>

@include problems/network/validip/solution.go

</details>

## Restore IP Addresses

<span class="badge medium">Medium</span> [LeetCode 93. Restore IP Addresses](https://leetcode.com/problems/restore-ip-addresses/) · тема: **перебор с возвратом (backtracking)**

Дана строка цифр `"25525511135"`. Расставьте три точки всеми способами, дающими корректный IPv4: `["255.255.11.135", "255.255.111.35"]`.

<details>
<summary>Решение</summary>

@include problems/network/restoreip/solution.go

</details>

## Протокол кадров поверх TCP

<span class="badge medium">Практика</span> · тема: **io.Reader, encoding/binary, net.Pipe**

TCP передаёт поток байт без границ сообщений. Реализуйте разметку префиксом длины: `WriteFrame(p)` пишет 4 байта длины (big-endian) и тело, `ReadFrame()` возвращает очередное сообщение целиком. Требования:

- работать, даже если поток приходит по одному байту;
- отказываться от кадров больше заданного размера (иначе злоумышленник пришлёт заголовок «4 ГБ», и сервер попытается выделить столько памяти);
- различать штатный конец потока (`io.EOF`) и обрыв посреди кадра (`io.ErrUnexpectedEOF`).

Тесты используют `net.Pipe` (настоящий `net.Conn` в памяти) и `iotest.OneByteReader`.

<details>
<summary>Решение</summary>

@include problems/network/framing/solution.go

</details>

## Балансировщик нагрузки: round-robin

<span class="badge medium">Практика</span> · тема: **sync/atomic, конкурентность**

`Next()` возвращает следующий живой бэкенд по кругу, пропуская упавшие; если живых нет — `ErrNoBackends`. Метод вызывается из тысяч горутин одновременно (по одной на запрос), поэтому никакого мьютекса на горячем пути: только атомики. Тест проверяет под `-race`, что 8000 параллельных запросов распределились по 4 бэкендам ровно поровну.

Используется в [балансировщике](/network/reverse-proxy/#пример-свой-балансировщик-нагрузки).

<details>
<summary>Решение</summary>

@include problems/network/balancer/solution.go

</details>

## Дополнительно

- **Расширьте TCP-чат**: команды `/nick имя` и `/list`, личные сообщения `/msg имя текст`.
- **Least connections**: добавьте в балансировщик алгоритм «наименьшее число активных запросов» на `atomic.Int64` и сравните с round-robin, когда один бэкенд медленный.
- **Сканер своих сервисов**: утилита, которая параллельно (не больше 100 горутин) проверяет список `host:port` из файла и печатает, какие доступны и за сколько миллисекунд ответили.
- LeetCode [751. IP to CIDR](https://leetcode.com/problems/ip-to-cidr/) (Premium) — битовые операции над IPv4; проверьте себя через `netip.Prefix`.
