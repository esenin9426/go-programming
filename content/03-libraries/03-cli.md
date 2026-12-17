---
title: CLI-приложения
description: Пакет flag, подкоманды, cobra; чтение stdin, коды выхода.
---

Go — отличный язык для утилит командной строки: один бинарник без зависимостей, кросс-компиляция `GOOS=linux GOARCH=arm64 go build`.

## flag

```go
func main() {
	var (
		model   = flag.String("model", "qwen3.5:2b", "модель LLM")
		maxTok  = flag.Int("max-tokens", 1024, "лимит токенов ответа")
		timeout = flag.Duration("timeout", 30*time.Second, "таймаут запроса")
		verbose = flag.Bool("v", false, "подробный вывод")
	)
	flag.Parse()
	prompt := strings.Join(flag.Args(), " ") // позиционные аргументы
	if prompt == "" {
		flag.Usage()
		os.Exit(2)
	}
	// ...
}
```

Подкоманды — через `flag.NewFlagSet`, как в генераторе этого сайта (`cmd/site/main.go`): `site serve`, `site build`.

## Чтение stdin и конвейеры Unix

```go
sc := bufio.NewScanner(os.Stdin)
sc.Buffer(make([]byte, 1024*1024), 10*1024*1024) // длинные строки (по умолчанию лимит 64 КБ)
for sc.Scan() {
	line := sc.Text()
	// ...
}
if err := sc.Err(); err != nil {
	log.Fatal(err)
}
```

```bash
cat logs.jsonl | go run ./cmd/summarize -model claude-haiku-5-5 > report.md
```

Правила хороших CLI: результат — в stdout, диагностика — в stderr, код выхода `0` при успехе и ненулевой при ошибке.

## cobra

[`spf13/cobra`](https://github.com/spf13/cobra) используют `kubectl`, `docker`, `gh`, `hugo`. Даёт вложенные подкоманды, автодополнение, генерацию справки:

```go
var rootCmd = &cobra.Command{Use: "ai", Short: "AI-инструменты курса"}

var askCmd = &cobra.Command{
	Use:   "ask [вопрос]",
	Short: "Задать вопрос модели",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		model, _ := cmd.Flags().GetString("model")
		return ask(cmd.Context(), model, strings.Join(args, " "))
	},
}

func main() {
	askCmd.Flags().String("model", "qwen3.5:2b", "модель")
	rootCmd.AddCommand(askCmd)
	if err := rootCmd.ExecuteContext(context.Background()); err != nil {
		os.Exit(1)
	}
}
```

Выбор: несколько флагов — `flag`; дерево команд и автодополнение — `cobra`.

## Проверьте себя

```quiz
? Как стандартный пакет `flag` принимает флаги?
+ `-name value` или `--name=value`, флаги до позиционных аргументов
- только длинные флаги `--name`
- только короткие `-n`
- флаги после аргументов, как в GNU
> Разбор останавливается на первом аргументе без `-`.

? Как утилите прочитать данные из конвейера (`cat file | tool`)?
- через `os.Args`
+ из `os.Stdin`, например `bufio.Scanner`
- через переменную окружения
- это невозможно в Go

? Когда стоит взять cobra вместо `flag`?
- всегда
+ когда нужны подкоманды (`tool add`, `tool list`), справка и автодополнение
- когда утилите нужен один флаг
- когда программа запускается в Docker
```
