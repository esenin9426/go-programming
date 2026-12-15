---
title: Деплой
description: Непрерывная доставка Go-сервиса из GitHub — окружения staging и production с подтверждением, сборка образа в ghcr.io с тегом коммита, выкладка в Kubernetes через kubectl и через GitOps с Argo CD, откат, публикация сайта курса на GitHub Pages.
---

CI отвечает на вопрос «можно ли сливать», CD — «как доставить слитое до пользователей». Конвейер для Go-сервиса обычно такой:

```text
PR → CI → merge в main → образ :sha → staging → (подтверждение) → production
```

## Окружения

**Settings → Environments** — `staging` и `production`. У окружения есть:

- **свои секреты и переменные** (адрес кластера, URL базы);
- **правила защиты**: обязательное подтверждение (required reviewers), задержка, разрешённые ветки (только `main` или только теги);
- **история деплоев** на странице репозитория.

Задача, которая указывает `environment: production`, остановится и будет ждать, пока назначенный человек нажмёт «Approve».

## Образ с тегом коммита

Тег `latest` для деплоя не подходит: непонятно, что именно запущено, и нельзя откатиться. Образ помечают SHA коммита:

```yaml
jobs:
  image:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      packages: write
    outputs:
      tag: ${{ steps.meta.outputs.version }}
    steps:
      - uses: actions/checkout@v7
      - uses: docker/setup-buildx-action@v4
      - uses: docker/login-action@v4
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}
      - id: meta
        uses: docker/metadata-action@v6
        with:
          images: ghcr.io/${{ github.repository }}
          tags: type=sha,format=long
      - uses: docker/build-push-action@v7
        with:
          push: true
          tags: ${{ steps.meta.outputs.tags }}
          cache-from: type=gha       # кэш слоёв в GitHub Actions:
          cache-to: type=gha,mode=max # go mod download не повторяется
```

Dockerfile — многоэтапный, из [модуля 11](/devops/docker/): сборка в `golang`, запуск в `distroless` или `scratch`.

## Вариант 1: kubectl из workflow

```yaml
  deploy-staging:
    needs: image
    runs-on: ubuntu-latest
    environment: staging
    steps:
      - uses: actions/checkout@v7
      - uses: azure/setup-kubectl@v5
      - name: Доступ к кластеру
        run: |
          mkdir -p ~/.kube
          echo "$KUBECONFIG_DATA" | base64 -d > ~/.kube/config
        env:
          KUBECONFIG_DATA: ${{ secrets.KUBECONFIG }}
      - name: Выкладка
        run: |
          kubectl set image deployment/notes notes=ghcr.io/${{ github.repository }}:${{ needs.image.outputs.tag }}
          kubectl rollout status deployment/notes --timeout=5m

  deploy-production:
    needs: [image, deploy-staging]
    runs-on: ubuntu-latest
    environment: production # ждёт подтверждения
    steps:
      # те же шаги с секретами окружения production
```

- `kubectl rollout status` ждёт, пока новые поды пройдут readiness-пробы ([модуль 11](/devops/kubernetes/)). Если не прошли за 5 минут, шаг падает, и это видно в PR.
- Откат: `kubectl rollout undo deployment/notes` или повторный запуск workflow старого коммита.
- Минус подхода: у CI есть доступ к кластеру (kubeconfig в секретах). В облаке его заменяют OIDC ([урок про безопасность](/github/security/#oidc-вместо-долгоживущих-ключей)).

## Вариант 2: GitOps с Argo CD

В GitOps CI **не трогает кластер**. Желаемое состояние лежит в git (манифесты или Helm-чарт), а оператор в кластере (Argo CD или Flux, оба написаны на Go) сам приводит кластер к этому состоянию.

```text
CI: образ :sha → коммит в репозиторий манифестов (image: ...:sha)
Argo CD: видит изменение → применяет в кластере → показывает статус
```

```yaml
  bump-manifests:
    needs: image
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
        with:
          repository: your-org/deploy        # отдельный репозиторий с манифестами
          token: ${{ secrets.DEPLOY_REPO_TOKEN }}
      - run: |
          cd apps/notes/staging
          kustomize edit set image notes=ghcr.io/${{ github.repository }}:${{ needs.image.outputs.tag }}
          git config user.name "ci-bot"
          git config user.email "ci-bot@users.noreply.github.com"
          git commit -am "notes: ${{ needs.image.outputs.tag }}"
          git push
```

Плюсы: у CI нет доступа к кластеру, история деплоев — это история git, откат — `git revert`, ручные правки в кластере Argo CD откатит сам. Это стандарт для компаний с несколькими кластерами.

## Миграции базы данных

Миграции — самая рискованная часть деплоя. Варианты:

- отдельная задача (Kubernetes Job или init-контейнер) перед выкладкой новой версии;
- сервис применяет миграции при старте (`goose` с `embed.FS`, [модуль 5](/databases/migrations-sqlc/)) — проще, но опасно при нескольких репликах без блокировки.

Правило совместимости: **новая схема должна работать со старым кодом**. Сначала добавить колонку и задеплоить код, который её пишет, а удалять старую — в следующем релизе. Иначе во время раскатки старые поды упадут.

## GitHub Pages: сайт этого курса

Статические сайты публикуются ещё проще. Workflow курса собирает сайт генератором из `cmd/site` и публикует его:

@include .github/workflows/pages.yml yaml

Включить один раз: **Settings → Pages → Source: GitHub Actions**. После каждого push в `main` курс обновится по адресу `https://<пользователь>.github.io/<репозиторий>/`.

Есть нюанс: ссылки в курсе абсолютные (`/basics/`), поэтому для адреса вида `you.github.io/go-programming/` нужен свой домен (Settings → Pages → Custom domain) или репозиторий с именем `you.github.io`. Это хорошая [задача для практикума](/github/practice/#дополнительно): добавить в генератор базовый путь.

## Проверьте себя

```quiz
? Почему для деплоя образ помечают SHA коммита, а не `latest`?
+ видно, какой именно код запущен
+ можно откатиться на конкретную версию
- `latest` нельзя загрузить в ghcr.io
- так образ меньше
> `latest` указывает то на одну сборку, то на другую.

? Чем GitOps отличается от `kubectl apply` из CI?
- GitOps работает без Kubernetes
+ CI только меняет манифесты в git, а оператор в кластере сам применяет изменения
- GitOps не поддерживает откат
- в GitOps не нужны образы
> У CI нет доступа к кластеру, история деплоев — это история git.

? Как сделать, чтобы деплой в production ждал подтверждения человека?
- добавить `sleep 3600` в шаг
+ указать `environment: production` с обязательными ревьюерами в настройках окружения
- запускать вручную через `workflow_dispatch`
- включить Dependabot
> Задача остановится до нажатия «Approve».

? Нужно удалить колонку из таблицы. Как безопасно выкатить изменение при постепенной раскатке подов?
- удалить колонку и выкатить код в одном релизе
+ сначала выкатить код, который колонку не использует, а удалить её в следующем релизе
- остановить все поды на время миграции
- миграции в Go не нужны
> Во время раскатки работают и старые, и новые поды.
```
