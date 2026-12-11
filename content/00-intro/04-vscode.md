---
title: VS Code для Go
description: Установка и настройка VS Code для Go, минималистичный интерфейс, горячие клавиши, отладка, тесты и задачи.
---

VS Code — бесплатный и самый популярный редактор для Go. Вместе с официальным расширением Go от команды Go в Google он умеет почти всё, что и платная GoLand. В этом уроке настроим его так, чтобы работать было удобно и приятно. В репозитории курса уже лежит готовая папка `.vscode/`. Её настройки VS Code применяет молча, без вопросов, а вот расширения нужно поставить один раз (как именно — ниже).

> Инструменты для Docker, баз данных, Kubernetes и AI мы добавим позже, в модулях, где они понадобятся. Здесь только база: Go, интерфейс, клавиши, отладка.

## Установка

1. Скачайте VS Code с [code.visualstudio.com](https://code.visualstudio.com) (macOS: `brew install --cask visual-studio-code`).
2. Включите запуск из терминала: `⇧⌘P` → **Shell Command: Install 'code' command in PATH**. Теперь проект открывается командой `code ~/GIT/go-programming`.
3. Установите расширение **Go** (`golang.go`): `⇧⌘X` → «Go» → Install.
4. `⇧⌘P` → **Go: Install/Update Tools** → отметьте всё → OK. Поставятся `gopls` (языковой сервер), `dlv` (отладчик Delve), `staticcheck` и другие.

Проверка: откройте любой `.go`-файл. Должны работать подсказки при наведении, переход к определению по `F12`, а в строке состояния внизу — версия Go.

> На Windows/Linux вместо `⌘` нажимайте `Ctrl`, вместо `⌥` — `Alt`. Полная таблица клавиш для обеих систем — ниже.

## Профиль для Go

Профили (**Code → Settings → Profiles**, или шестерёнка внизу слева → **Profiles**) хранят отдельный набор расширений, настроек и клавиш. Создайте профиль **Go**: тогда расширения для Python, фронтенда и прочего не будут мешать и замедлять редактор. Профиль привязывается к папке и включается сам при её открытии.

## Настройки для Go

Настройки бывают пользовательскими (для всех проектов: `⇧⌘P` → **Preferences: Open User Settings (JSON)**) и настройками рабочей области (`.vscode/settings.json` в проекте, коммитятся вместе с кодом). Вот что лежит в курсе:

@include .vscode/settings.json jsonc

Что здесь важно:

- **`formatOnSave` + `organizeImports`** — при сохранении код форматируется, а импорты добавляются и удаляются сами. Вы просто пишете `strings.Fields(...)`, и `import "strings"` появляется автоматически.
- **`gofumpt`** — более строгая версия `gofmt`, принятая во многих командах. Её результат по-прежнему валиден для `gofmt`.
- **`staticcheck`** — лучший статический анализатор для Go: находит ошибки, которые пропускает `go vet`.
- **Inlay hints** — серые подсказки с именами параметров прямо в коде: `Search(nums: xs, target: 5)`.
- **`go.testFlags`** — тесты, запущенные из редактора, сразу идут с `-race`.

### Рекомендуемые расширения

Файл `.vscode/extensions.json` подсказывает VS Code, что поставить. Иногда при первом открытии проекта справа внизу всплывает уведомление «Do you want to install the recommended extensions?». Но оно показывается один раз, через несколько секунд прячется в колокольчик и часто вообще не появляется. Поэтому надёжнее поставить расширения вручную:

1. `⇧⌘X` → в строке поиска введите **@recommended**.
2. В разделе **Workspace Recommendations** нажмите значок облака со стрелкой (**Install Workspace Recommended Extensions**) — поставится всё сразу. Или нажимайте **Install** у каждого расширения по отдельности.

Или одной командой в терминале (если команда `code` установлена, см. шаг 2 установки):

```bash
cd ~/GIT/go-programming
sed -e 's,//.*,,' .vscode/extensions.json | grep -o '"[a-z0-9.-]*\.[a-z0-9.-]*"' | tr -d '"' | xargs -n1 code --install-extension
```

### Если настройки не применились

- **Открыта не та папка.** Открывать нужно корень `~/GIT/go-programming` (**File → Open Folder…**), а не подпапку и не отдельный файл. В проводнике слева вверху должна быть видна папка `.vscode`.
- **Restricted Mode.** Если в заголовке окна или в строке состояния написано **Restricted Mode**, VS Code не доверяет папке и игнорирует часть её настроек. Нажмите на надпись → **Trust**.
- **Не установлено расширение Go.** Настройки `go.*` и `gopls` молча ничего не делают без расширения `golang.go`, и форматирование при сохранении тоже не работает.
- **Проверка.** `⌘,` → вкладка **Workspace** (вверху, рядом с **User**). Там должны быть видны настройки проекта, например **Go: Test Flags** = `-race -count=1 -v`. Если их там нет, VS Code не прочитал `.vscode/settings.json`.

@include .vscode/extensions.json jsonc

Сейчас достаточно первых трёх: **Go**, **Error Lens** (ошибки компиляции видны прямо в строке, без наведения) и **GitLens**. Остальные пригодятся в своих модулях.

## Минималистичный интерфейс

По умолчанию в VS Code много панелей, кнопок и рамок. Ниже настройки, которые оставляют на экране только код, а всё остальное прячут до вызова клавишами. Добавьте их в **пользовательские** настройки (`⇧⌘P` → **Preferences: Open User Settings (JSON)**):

```jsonc
{
  // ---------- Тема и шрифт ----------
  "workbench.colorTheme": "GitHub Dark Default",     // расширение GitHub.github-vscode-theme
  "workbench.iconTheme": "symbols",                  // расширение miguelsolorio.symbols
  "workbench.productIconTheme": "fluent-icons",      // расширение miguelsolorio.fluent-icons
  "editor.fontFamily": "'JetBrains Mono', Menlo, monospace",
  "editor.fontSize": 14,
  "editor.lineHeight": 1.6,
  "editor.fontLigatures": true,                      // := != <- в виде лигатур
  "terminal.integrated.fontSize": 13,

  // ---------- Убираем лишнее ----------
  "workbench.activityBar.location": "hidden",        // панель иконок слева (вызывается клавишами)
  "workbench.layoutControl.enabled": false,
  "workbench.editor.showTabs": "single",             // одна вкладка-заголовок; переключение через ⌘P
  "workbench.tips.enabled": false,
  "workbench.startupEditor": "none",
  "window.commandCenter": false,
  "breadcrumbs.enabled": false,
  "editor.minimap.enabled": false,
  "editor.scrollbar.verticalScrollbarSize": 6,
  "editor.scrollbar.horizontalScrollbarSize": 6,
  "editor.overviewRulerBorder": false,
  "editor.hideCursorInOverviewRuler": true,
  "editor.renderLineHighlight": "gutter",
  "editor.lineNumbers": "relative",                  // удобно для «перейти на 5 строк вниз»
  "editor.glyphMargin": true,                        // место для точек останова
  "editor.folding": false,
  "editor.guides.indentation": false,
  "editor.stickyScroll.enabled": true,               // имя функции «прилипает» к верху при прокрутке
  "editor.cursorBlinking": "solid",
  "editor.cursorSmoothCaretAnimation": "on",
  "editor.smoothScrolling": true,
  "editor.padding.top": 12,
  "explorer.compactFolders": false,
  "explorer.confirmDragAndDrop": false,
  "files.trimTrailingWhitespace": true,
  "files.insertFinalNewline": true,

  // ---------- Терминал ----------
  "terminal.integrated.defaultLocation": "editor",   // терминал открывается как вкладка (⌃`)
  "terminal.integrated.cursorStyle": "line",

  // ---------- Режим Zen (⌘K Z) ----------
  "zenMode.centerLayout": true,
  "zenMode.hideLineNumbers": false,
  "zenMode.fullScreen": false
}
```

Шрифт [JetBrains Mono](https://www.jetbrains.com/lp/mono/) поставьте отдельно: `brew install --cask font-jetbrains-mono`. Если тёмная тема утомляет, попробуйте `GitHub Light Default` или минималистичную `Min Dark` (`miguelsolorio.min-theme`).

Скрытые панели вызываются клавишами: `⌘B` — проводник, `⇧⌘F` — поиск, `⌃⇧G` — git, `⇧⌘D` — отладка, `⇧⌘X` — расширения. Если нужно вернуть панель иконок, поставьте `"workbench.activityBar.location": "top"`: тогда она станет компактной строкой над проводником.

## Горячие клавиши

Главное правило: **`⇧⌘P` (Command Palette) находит любую команду**, и рядом с ней сразу видна её клавиша. Если что-то делаете мышью дважды, найдите эту команду в палитре и запомните клавишу.

### Навигация

| Действие | macOS | Windows / Linux |
|---|---|---|
| Палитра команд | `⇧⌘P` | `Ctrl+Shift+P` |
| Открыть файл по имени | `⌘P` | `Ctrl+P` |
| Перейти к символу в файле (функции, типы) | `⇧⌘O` | `Ctrl+Shift+O` |
| Перейти к символу в проекте | `⌘T` | `Ctrl+T` |
| Перейти к строке | `⌃G` | `Ctrl+G` |
| Перейти к определению | `F12` / `⌘`+клик | `F12` / `Ctrl`+клик |
| Посмотреть определение во всплывающем окне | `⌥F12` | `Alt+F12` |
| **Реализации интерфейса** | `⌘F12` | `Ctrl+F12` |
| Все использования | `⇧F12` | `Shift+F12` |
| Назад / вперёд по истории переходов | `⌃-` / `⌃⇧-` | `Alt+←` / `Alt+→` |
| Следующая / предыдущая ошибка | `F8` / `⇧F8` | `F8` / `Shift+F8` |
| Последние открытые файлы | `⌃Tab` | `Ctrl+Tab` |

### Редактирование

| Действие | macOS | Windows / Linux |
|---|---|---|
| **Быстрое исправление** (импорт, заполнить структуру, реализовать интерфейс) | `⌘.` | `Ctrl+.` |
| **Переименовать символ** во всём проекте | `F2` | `F2` |
| Подсказка автодополнения | `⌃Space` | `Ctrl+Space` |
| Сигнатура функции | `⇧⌘Space` | `Ctrl+Shift+Space` |
| Закомментировать строку | `⌘/` | `Ctrl+/` |
| Переместить строку вверх / вниз | `⌥↑` / `⌥↓` | `Alt+↑` / `Alt+↓` |
| Скопировать строку вниз | `⇧⌥↓` | `Shift+Alt+↓` |
| Удалить строку | `⇧⌘K` | `Ctrl+Shift+K` |
| Вставить строку ниже / выше | `⌘Enter` / `⇧⌘Enter` | `Ctrl+Enter` / `Ctrl+Shift+Enter` |
| Расширить / сузить выделение | `⌃⇧⌘→` / `⌃⇧⌘←` | `Shift+Alt+→` / `Shift+Alt+←` |
| Отформатировать файл | `⇧⌥F` | `Shift+Alt+F` |

### Множественные курсоры

| Действие | macOS | Windows / Linux |
|---|---|---|
| Выделить следующее такое же слово | `⌘D` | `Ctrl+D` |
| Выделить все вхождения | `⇧⌘L` | `Ctrl+Shift+L` |
| Курсор выше / ниже | `⌥⌘↑` / `⌥⌘↓` | `Ctrl+Alt+↑` / `Ctrl+Alt+↓` |
| Курсор в любом месте | `⌥`+клик | `Alt`+клик |
| Курсоры в конец каждой выделенной строки | `⇧⌥I` | `Shift+Alt+I` |

### Окна и панели

| Действие | macOS | Windows / Linux |
|---|---|---|
| Показать / скрыть боковую панель | `⌘B` | `Ctrl+B` |
| Терминал | `` ⌃` `` | `` Ctrl+` `` |
| Нижняя панель (Problems, Output, Debug) | `⌘J` | `Ctrl+J` |
| Список проблем | `⇧⌘M` | `Ctrl+Shift+M` |
| Поиск по всем файлам | `⇧⌘F` | `Ctrl+Shift+F` |
| Разделить редактор | `⌘\` | `Ctrl+\` |
| Переключиться между половинами | `⌘1` / `⌘2` | `Ctrl+1` / `Ctrl+2` |
| Закрыть вкладку / вернуть закрытую | `⌘W` / `⇧⌘T` | `Ctrl+W` / `Ctrl+Shift+T` |
| Режим Zen | `⌘K Z` | `Ctrl+K Z` |
| Все сочетания клавиш | `⌘K ⌘S` | `Ctrl+K Ctrl+S` |

### Отладка

| Действие | Клавиша |
|---|---|
| Запустить с отладчиком / продолжить | `F5` |
| Запустить без отладчика | `⌃F5` / `Ctrl+F5` |
| Точка останова | `F9` |
| Шаг с обходом / с заходом / выйти | `F10` / `F11` / `⇧F11` |
| Остановить | `⇧F5` / `Shift+F5` |

### Свои клавиши для Go

Расширение Go добавляет удобные команды, но клавиш у них нет. Назначьте их в `⇧⌘P` → **Preferences: Open Keyboard Shortcuts (JSON)**:

```jsonc
[
  // тест под курсором / тесты пакета
  { "key": "cmd+; t", "command": "go.test.cursor", "when": "editorLangId == go" },
  { "key": "cmd+; p", "command": "go.test.package", "when": "editorLangId == go" },
  // переключиться между foo.go и foo_test.go
  { "key": "cmd+; f", "command": "go.toggle.test.file", "when": "editorLangId == go" },
  // повторить последний запуск тестов
  { "key": "cmd+; l", "command": "testing.reRunLastRun" },
  // добавить json-теги к полям структуры под курсором
  { "key": "cmd+; j", "command": "go.add.tags", "when": "editorLangId == go" }
]
```

На Windows/Linux замените `cmd` на `ctrl`.

## Возможности расширения Go, которые экономят время

Почти всё вызывается через `⌘.` (быстрое исправление), стоя на нужном месте:

- **Заполнить структуру:** напишите `u := User{}`, курсор внутрь `{}`, `⌘.` → **Fill User**, и появятся все поля с нулевыми значениями.
- **Реализовать интерфейс:** на типе `⌘.` → **Implement interface** → введите `io.Reader`, и будут созданы заглушки методов.
- **Извлечь функцию или переменную:** выделите код, `⌘.` → **Extract function**.
- **Обработка ошибок:** у вызова, возвращающего `error`, правая часть `⌘.` предлагает обернуть результат в `if err != nil`.
- **Теги структуры:** `⇧⌘P` → **Go: Add Tags To Struct Fields**.
- **Заготовка теста:** на функции `⇧⌘P` → **Go: Generate Unit Tests For Function**, и будет создан табличный тест.
- **Сниппеты:** наберите префикс и нажмите Tab: `iferr` (проверка `if err != nil`), `forr` (`for range`), `sel` (`select`), `go` (горутина), `tf` (тест), `tdt` (табличный тест), `bf` (бенчмарк), `hand` (HTTP-обработчик), `fmain` (функция `main`), `pkgm` (`package main` с `main`).

### Тесты прямо в редакторе

Над каждой функцией `TestXxx` и `BenchmarkXxx` появляются ссылки **run test | debug test**, а слева у функции — зелёный треугольник. Панель **Testing** (колба в боковой панели или `⇧⌘P` → **Testing: Focus on Test Explorer View**) показывает все тесты проекта деревом, включая подтесты табличных тестов.

После запуска с покрытием (`⇧⌘P` → **Go: Toggle Test Coverage In Current Package**) непокрытые строки подсвечиваются на полях.

## Отладка

Отладчик Go — **Delve**. Конфигурации запуска хранятся в `.vscode/launch.json`. В курсе уже есть готовые:

@include .vscode/launch.json jsonc

Как пользоваться:

1. Поставьте точку останова: клик слева от номера строки или `F9`.
2. Выберите конфигурацию в панели **Run and Debug** (`⇧⌘D`) и нажмите `F5`.
3. Слева видны переменные, стек вызовов и **все горутины**, справа — код. В **Debug Console** можно вычислять выражения: `len(items)`, `user.Name`.

Полезные приёмы:

- **Условная точка останова:** правый клик на точке → **Edit Condition** → `id == 42`. Останавливается только тогда, когда условие истинно.
- **Logpoint:** правый клик на поле → **Add Logpoint** → `пришёл запрос {r.URL.Path}`. Печатает в консоль без остановки и без правки кода.
- **Секреты из `.env`:** параметр `envFile` подставляет переменные окружения, а сам `.env` уже добавлен в `.gitignore`.

Отладку горутин и гонок разберём в [модуле 2](/concurrency/race-memory-model/#отладка-горутин-в-vs-code).

## Задачи (tasks)

Частые команды удобно не набирать каждый раз в терминале, а вызывать списком: `⇧⌘P` → **Tasks: Run Task**. `⇧⌘B` запускает задачу сборки по умолчанию, тестовую задачу удобно повесить на свою клавишу.

@include .vscode/tasks.json jsonc

`problemMatcher: $go` превращает ошибки компилятора в кликабельный список в **Problems** (`⇧⌘M`).

Задача **«Упражнения: проверить открытое»** проверяет упражнение, файл которого сейчас открыт: VS Code подставляет его каталог в `${relativeFileDirname}`. Удобный цикл: правка в `exercise.go` → `⇧⌘P` → Run Task → ответ через секунду.

## Встроенный терминал и Git

- `` ⌃` `` открывает терминал. `⌘\` в терминале делит его на два: в одном `go run`, в другом `curl`.
- Ссылки вида `main.go:42:7` в выводе `go build` и `go test` кликабельны с `⌘`.
- Git: `⌃⇧G` открывает изменения, клик по файлу показывает diff. Чтобы закоммитить, введите сообщение и нажмите `⌘Enter`. GitLens показывает автора и коммит каждой строки прямо в коде.

## Проверьте себя

```quiz
? Какое расширение нужно для работы с Go в VS Code?
+ официальное расширение Go от команды Go (использует `gopls`)
- Go Tools от Microsoft
- никакое, поддержка встроена
- Golang Debugger
> Расширение ставит `gopls`, отладчик `dlv` и другие инструменты.

? Что такое `gopls`?
- компилятор Go
+ языковой сервер: автодополнение, переход к определению, переименование, подсказки
- пакетный менеджер
- линтер
> Тот же `gopls` работает в Vim, Neovim, GoLand и других редакторах.

? Каким отладчиком VS Code отлаживает Go-программы?
- gdb
+ Delve (`dlv`)
- lldb
- pdb
```

## Что дальше

Остальное будем подключать по мере надобности:

| Модуль | Что добавим в VS Code |
|---|---|
| [1. Основы](/basics/packages-testing/#тесты-и-бенчмарки-в-vs-code) | тесты, покрытие, бенчмарки и фаззинг из редактора |
| [2. Конкурентность](/concurrency/race-memory-model/#отладка-горутин-в-vs-code) | отладка горутин, `-race` |
| [3. Библиотеки](/libraries/net-http/#проверяем-api-из-vs-code-rest-client) | REST Client — HTTP-запросы из `.http`-файлов |
| [4. Базы данных](/databases/#postgresql-и-clickhouse-в-vs-code) | клиент PostgreSQL и ClickHouse в редакторе |
| [5. Docker и K8s](/devops/#docker-и-kubernetes-в-vs-code) | Container Tools, Kubernetes, Dev Containers |
| [6. AI](/ai/#ai-инструменты-в-vs-code) | Claude Code в VS Code, `.http`-запросы к LLM API |
