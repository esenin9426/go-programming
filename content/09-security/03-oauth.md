---
title: OAuth 2.0 и вход через GitHub
description: OAuth 2.0 и OpenID Connect простыми словами — роли, Authorization Code с PKCE, параметр state, области доступа; вход через GitHub на golang.org/x/oauth2; токены между сервисами; API-ключи.
---

**OAuth 2.0** — протокол, по которому пользователь разрешает приложению действовать от своего имени в другом сервисе, **не отдавая пароль**. «Войти через GitHub/Google/Яндекс» — это OAuth (точнее, OpenID Connect поверх него).

## Роли

- **Владелец ресурса** — пользователь.
- **Клиент** — ваше приложение.
- **Сервер авторизации** — тот, кто спрашивает пользователя «разрешить?» и выдаёт токены (GitHub, Google, Keycloak, Auth0).
- **Сервер ресурсов** — API, к которому нужен доступ (GitHub API).

## Authorization Code + PKCE

Единственный рекомендуемый сегодня поток для приложений с пользователем:

1. Пользователь жмёт «Войти». Приложение генерирует **state** (защита от CSRF) и **code verifier** (PKCE), сохраняет их в cookie и перенаправляет на сервер авторизации с `state` и хэшем verifier (`code_challenge`).
2. Пользователь входит на GitHub и разрешает доступ.
3. GitHub перенаправляет обратно на `/callback?code=...&state=...`.
4. Приложение проверяет, что `state` совпадает с сохранённым, и меняет `code` на токен, передавая `verifier` и `client_secret` **с сервера**, а не из браузера.
5. С токеном приложение получает профиль пользователя и создаёт **свою** сессию.

Зачем каждый элемент:

- **`state`** — без него атакующий может «залогинить» жертву в свой аккаунт, подсунув ей ссылку на callback со своим `code`.
- **PKCE** — если `code` перехватят (через логи, историю браузера, вредоносное приложение на телефоне), его нельзя обменять без verifier. Сначала PKCE придумали для мобильных приложений, сейчас его рекомендуют всем (OAuth 2.1).
- **Минимальные scopes** — просите только нужное: для входа хватает `read:user`, не `repo`.

Потоки **Implicit** (токен сразу в URL) и **Password** (приложение спрашивает пароль от GitHub) устарели, их не используют.

## Вход через GitHub на Go

Пакет `golang.org/x/oauth2` реализует поток, включая PKCE (`GenerateVerifier`, `S256ChallengeOption`, `VerifierOption`). Пример целиком: вход, серверные сессии, выход с защитой от CSRF.

@include examples/security/oauth/main.go

Что проверено: без настоящих ключей GitHub `/login` отвечает редиректом на `github.com/login/oauth/authorize` с `code_challenge_method=S256` и `state`, callback с чужим `state` получает 400, а кросс-сайтовый `POST /logout` отклоняется с 403.

## OpenID Connect

OAuth отвечает на вопрос «что приложению можно делать», а не «кто пользователь». **OpenID Connect** (OIDC) добавляет к OAuth **ID token** — JWT с данными пользователя (`sub`, `email`), подписанный провайдером. Google, Microsoft, Keycloak, Яндекс ID, Auth0 поддерживают OIDC. GitHub — нет, поэтому в примере профиль запрашивается через API.

С OIDC вместо запроса профиля проверяют ID token по открытым ключам провайдера (JWKS) библиотекой `github.com/coreos/go-oidc/v3`:

```go
provider, _ := oidc.NewProvider(ctx, "https://accounts.google.com") // читает /.well-known/openid-configuration
verifier := provider.Verifier(&oidc.Config{ClientID: clientID})

rawID, _ := tok.Extra("id_token").(string)
idToken, err := verifier.Verify(ctx, rawID) // подпись, iss, aud, exp
var claims struct{ Email string `json:"email"`; Verified bool `json:"email_verified"` }
idToken.Claims(&claims)
```

## Между сервисами: client credentials

Когда сервис вызывает другой сервис без участия пользователя, используется поток **client credentials**: сервис меняет свой `client_id` и `client_secret` на короткоживущий токен. В Go — пакет `golang.org/x/oauth2/clientcredentials`, который сам получает и обновляет токен:

```go
cfg := clientcredentials.Config{ClientID: id, ClientSecret: secret, TokenURL: "https://auth.internal/token", Scopes: []string{"billing.read"}}
client := cfg.Client(ctx) // *http.Client, который добавляет Authorization: Bearer ...
```

В Kubernetes вместо секретов всё чаще используют идентичность самой нагрузки: токены сервисных аккаунтов, SPIFFE, mTLS через service mesh ([mTLS в Go](/network/https/)).

## API-ключи

Для API, к которым обращаются программы клиентов, часто хватает ключей. Правила:

- ключ — 32+ случайных байта из `crypto/rand` с префиксом, по которому его узнают сканеры утечек: `sk_live_...`;
- в базе хранится **хэш** ключа (SHA-256 достаточно: ключ случайный и длинный, перебором его не найти), а сам ключ показывается пользователю один раз;
- у ключа есть владелец, права, срок действия и дата последнего использования;
- ключ передаётся в заголовке `Authorization`, а не в URL: URL попадают в логи прокси и историю браузера.

## Проверьте себя

```quiz
? Зачем параметр `state` в потоке Authorization Code?
- чтобы передать роль пользователя
+ чтобы callback нельзя было вызвать с чужим `code` (защита от CSRF)
- для выбора scopes
- чтобы GitHub знал адрес возврата
> Приложение сохраняет `state` в cookie и сверяет со значением из callback.

? От чего защищает PKCE?
- от перебора пароля пользователя
+ от использования перехваченного `code`: без code verifier его не обменять на токен
- от XSS на странице входа
- от подделки ID token
> PKCE привязывает обмен кода к тому, кто начал вход.

? Чем OpenID Connect отличается от OAuth 2.0?
- OIDC — устаревшая версия OAuth
+ OIDC добавляет ID token — подписанный JWT с данными о пользователе
- OIDC работает без HTTPS
- OIDC не использует токены доступа
> OAuth отвечает на вопрос «что можно делать», OIDC — «кто пользователь».

? Как хранить API-ключи клиентов в базе?
- в открытом виде, чтобы показывать при необходимости
- зашифрованными AES с ключом в коде
+ хэшем, а сам ключ показать пользователю один раз
- в cookie пользователя
> Если база утечёт, по хэшам длинных случайных ключей их не восстановить.
```
