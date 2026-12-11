---
title: Безопасность репозитория
description: Защита Go-репозитория на GitHub — правила для веток и обязательные проверки, CODEOWNERS, Dependabot для модулей и actions, поиск секретов и push protection, CodeQL для Go, закрепление actions по SHA, опасный pull_request_target, OIDC вместо долгоживущих ключей, OpenSSF Scorecard.
---

Репозиторий — часть цепочки поставки: через него код попадает на серверы и к пользователям. Атаки на цепочку поставки сегодня одни из самых опасных: подменённый action в CI, украденный токен публикации, вредоносная зависимость. Ниже — настройки, которые закрывают большинство сценариев.

## Правила для веток

**Settings → Rules → Rulesets → New branch ruleset** для `main`:

- **Require a pull request before merging** — прямые push в `main` запрещены, даже для администраторов;
- **Required approvals: 1** и **Dismiss stale approvals** — одобрение сбрасывается после новых коммитов;
- **Require status checks to pass** — выберите задачи CI (`lint`, `test`, `site`, `vuln`). Пока они не зелёные, кнопка Merge неактивна;
- **Require branches to be up to date** — PR проверяется на актуальном `main`. Для больших команд вместо этого используют **merge queue**: GitHub сам по очереди проверяет и сливает PR;
- **Block force pushes** и **Restrict deletions**;
- по желанию — **Require signed commits** (подпись SSH-ключом: `git config gpg.format ssh`).

Без этих правил всё остальное — рекомендации: CI может падать, а код всё равно сливается.

## CODEOWNERS

Файл `.github/CODEOWNERS` назначает обязательных ревьюеров по путям:

```text
# по умолчанию — команда backend
*                       @your-org/backend
# миграции базы смотрит DBA
/migrations/            @your-org/dba
# CI и релизы — только платформенная команда
/.github/               @your-org/platform
/.goreleaser.yaml       @your-org/platform
```

Вместе с правилом «Require review from Code Owners» изменить workflow без одобрения платформенной команды нельзя. Это важно: workflow выполняется с секретами.

## Dependabot

Файл конфигурации курса:

@include .github/dependabot.yml yaml

- **`gomod`** — обновления модулей Go, по одному PR на зависимость или группами;
- **`github-actions`** — обновления версий actions в workflow. Об этом часто забывают, а старые actions перестают работать, когда GitHub обновляет Node.js на раннерах;
- **`docker`** — базовые образы в Dockerfile;
- **Dependabot alerts** и **security updates** (Settings → Code security) — PR с исправлением приходит сразу, как только в используемой версии находят уязвимость. Для Go GitHub использует ту же базу, что `govulncheck`.

CI проверяет каждый PR Dependabot. Если всё зелёное, обновление patch- и minor-версий обычно сливают сразу. Для этого есть auto-merge (`gh pr merge --auto --squash`) по условию из `dependabot/fetch-metadata`.

## Секреты в коде

**Settings → Code security → Secret scanning** и **Push protection**. GitHub проверяет каждый push на ключи сотен сервисов (AWS, Stripe, Slack, OpenAI, GitHub токены) и **блокирует push**, если нашёл ключ. Для публичных репозиториев это включено бесплатно. Для своих форматов ключей можно добавить шаблоны (например, `sk_live_...` из [урока про API-ключи](/security/oauth/#api-ключи)).

Если секрет всё-таки попал в репозиторий — [отзовите его](/security/secrets/#секреты-в-git), удаление коммита не поможет.

## CodeQL

**CodeQL** — статический анализ безопасности от GitHub, поддерживает Go. Он строит граф потоков данных и ищет пути от пользовательского ввода к опасным местам: SQL, командам, путям файлов, редиректам, логам. Найденное появляется во вкладке Security и в PR.

```yaml
# .github/workflows/codeql.yml
name: CodeQL
on:
  push: { branches: [main] }
  pull_request:
  schedule: [{ cron: "0 4 * * 1" }]
permissions:
  contents: read
jobs:
  analyze:
    runs-on: ubuntu-latest
    permissions:
      security-events: write # загрузить результаты во вкладку Security
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with: { go-version-file: go.mod }
      - uses: github/codeql-action/init@v4
        with: { languages: go }
      - uses: github/codeql-action/autobuild@v4
      - uses: github/codeql-action/analyze@v4
```

Проще — включить **Default setup** в Settings → Code security, тогда файл не нужен. CodeQL и `gosec` пересекаются, но CodeQL глубже отслеживает данные между функциями, а `gosec` быстрее и работает локально.

## Закрепление actions по SHA

`uses: some-org/some-action@v2` — тег, а тег можно перенести на другой коммит. Если аккаунт автора action взломают, вредоносный код попадёт во все репозитории, использующие `@v2`. Такие атаки уже были (в 2025 году был скомпрометирован популярный `tj-actions/changed-files`, и он печатал секреты в логи тысяч репозиториев).

Защита — закрепить полный SHA коммита:

```yaml
- uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
```

SHA неизменяем. Комментарий с версией нужен людям, а Dependabot обновляет и SHA, и комментарий. Разумный компромисс: официальные actions (`actions/*`, `github/*`) — по тегу, сторонние — по SHA. Узнать SHA тега:

```bash
git ls-remote https://github.com/actions/checkout refs/tags/v7.0.1
```

## pull_request_target — опасный триггер

`pull_request` из форка выполняется **без секретов** и с токеном только для чтения. `pull_request_target` выполняется **в контексте основного репозитория — с секретами и правами на запись**. Он нужен для безобидных задач: поставить метку, написать комментарий.

Опасная комбинация — `pull_request_target` плюс checkout кода из PR:

```yaml
on: pull_request_target
jobs:
  test:
    steps:
      - uses: actions/checkout@v7
        with:
          ref: ${{ github.event.pull_request.head.sha }} # код атакующего…
      - run: go test ./...                              # …выполняется с вашими секретами
```

Атакующий присылает PR с `init()` или `TestMain`, который отправляет секреты на его сервер. Правило: в `pull_request_target` **никогда не выполняйте код из PR**.

## OIDC вместо долгоживущих ключей

Классический деплой из CI — ключ облака в секретах репозитория. Ключ живёт годами, и его утечка — катастрофа. Современный способ — **OpenID Connect**: GitHub выдаёт запуску подписанный токен «я — workflow `deploy.yml` из репозитория `you/app`, ветка `main`», а облако по заранее настроенному доверию меняет его на временные учётные данные на 1 час.

```yaml
permissions:
  id-token: write # разрешить запуску получить OIDC-токен
  contents: read
steps:
  - uses: aws-actions/configure-aws-credentials@v5
    with:
      role-to-assume: arn:aws:iam::123456789012:role/deploy-app
      aws-region: eu-central-1
```

В секретах ничего не хранится, а доверие можно ограничить конкретной веткой или окружением. Так же работают GCP (Workload Identity Federation), Azure и Yandex Cloud, а в курсе тот же механизм использует публикация на GitHub Pages. Версии actions облачных провайдеров уточняйте в их документации.

## Оценка: OpenSSF Scorecard

[Scorecard](https://github.com/ossf/scorecard) (написан на Go) проверяет репозиторий по двум десяткам практик из этого урока: правила веток, закреплённые зависимости, права токенов, наличие SAST, подписанные релизы, — и выставляет оценку от 0 до 10. Запускается как action `ossf/scorecard-action@v2` или локально:

```bash
scorecard --repo=github.com/you/app
```

## Чек-лист репозитория

- [ ] ruleset для `main`: только через PR, обязательные проверки, без force push;
- [ ] CODEOWNERS для `.github/` и миграций;
- [ ] `permissions: contents: read` по умолчанию во всех workflow;
- [ ] Dependabot для `gomod`, `github-actions`, `docker`;
- [ ] secret scanning с push protection;
- [ ] CodeQL или `gosec` в CI, `govulncheck` по расписанию;
- [ ] сторонние actions закреплены по SHA;
- [ ] нет `pull_request_target` с checkout кода из PR;
- [ ] деплой через OIDC, без ключей облака в секретах;
- [ ] релизы с контрольными суммами и подтверждением происхождения.

## Проверьте себя

```quiz
? Чем `pull_request_target` опаснее `pull_request`?
- он медленнее
+ он выполняется с секретами и правами на запись основного репозитория
- он не запускается для форков
- он не поддерживает матрицы
> Поэтому в нём нельзя выполнять код из PR.

? Зачем закреплять сторонний action по SHA коммита, а не по тегу `@v2`?
- так он быстрее скачивается
+ тег можно перенести на вредоносный коммит, а SHA неизменяем
- GitHub не поддерживает теги для actions
- SHA короче тега
> Dependabot умеет обновлять и SHA, и комментарий с версией.

? Что даёт деплой через OIDC по сравнению с ключом облака в секретах?
+ в репозитории не хранится долгоживущий ключ
+ временные учётные данные выдаются только нужному workflow и ветке
- деплой работает без интернета
- не нужны права `id-token: write`
> Утечь нечему: токен живёт минуты и привязан к конкретному запуску.

? Что нужно, чтобы PR нельзя было слить с красным CI?
- включить Dependabot
+ правило для ветки с обязательными проверками (required status checks)
- добавить CODEOWNERS
- написать в README
```
