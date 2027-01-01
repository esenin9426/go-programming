// Агент, который работает с файлами в одном каталоге, — на harness из
// examples/ai/harness и локальной модели.
//
// Инструменты: list_dir и read_file (безопасные), write_file (опасный:
// перед записью агент спрашивает разрешение в терминале). Доступ к файлам
// идёт через os.Root, поэтому модель не выйдет за пределы каталога даже
// через "../" или символическую ссылку.
//
//	go run ./examples/ai/workspace -dir ./content/12-ai "Какие уроки в модуле? Запиши их список в lessons.txt"
//	LLM_MODEL=qwen3.5:2b go run ./examples/ai/workspace -dir . "..."
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"path"
	"strings"
	"time"

	"github.com/esenin9426/go-programming/examples/ai/harness"
	"github.com/esenin9426/go-programming/examples/ai/llm"
)

type pathIn struct {
	Path string `json:"path"`
}

type writeIn struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

func tools(root *os.Root) []harness.Tool {
	str := map[string]any{"type": "string"}
	pathParam := map[string]any{"path": map[string]any{"type": "string", "description": "путь относительно рабочего каталога; \".\" — сам каталог"}}
	list := harness.Typed("list_dir", "Список файлов и каталогов", pathParam, []string{"path"},
		func(_ context.Context, in pathIn) (string, error) {
			entries, err := fs.ReadDir(root.FS(), clean(in.Path))
			if err != nil {
				return "", err
			}
			var b strings.Builder
			for _, e := range entries {
				name := e.Name()
				if e.IsDir() {
					name += "/"
				}
				fmt.Fprintln(&b, name)
			}
			return b.String(), nil
		})
	read := harness.Typed("read_file", "Прочитать текстовый файл", pathParam, []string{"path"},
		func(_ context.Context, in pathIn) (string, error) {
			f, err := root.Open(clean(in.Path))
			if err != nil {
				return "", err
			}
			defer f.Close()
			data, err := io.ReadAll(io.LimitReader(f, 256<<10))
			return string(data), err
		})
	write := harness.Typed("write_file", "Создать или перезаписать файл",
		map[string]any{"path": str, "content": str}, []string{"path", "content"},
		func(_ context.Context, in writeIn) (string, error) {
			if err := root.WriteFile(clean(in.Path), []byte(in.Content), 0o644); err != nil {
				return "", err
			}
			return fmt.Sprintf("записано %d байт в %s", len(in.Content), in.Path), nil
		})
	write.Dangerous = true
	return []harness.Tool{list, read, write}
}

// clean приводит путь от модели к виду, который принимает io/fs: модели
// любят "/", "./" и завершающий слэш.
// Выход за каталог всё равно невозможен — это гарантирует os.Root.
func clean(p string) string {
	p = strings.TrimLeft(strings.TrimSpace(p), "/")
	if p == "" {
		return "."
	}
	return path.Clean(p) // "./a/" → "a": io/fs принимает только такие пути
}

// approve спрашивает пользователя в терминале.
func approve(in *bufio.Reader) func(context.Context, harness.Call) bool {
	return func(_ context.Context, c harness.Call) bool {
		var args writeIn
		_ = json.Unmarshal(c.Args, &args)
		preview := args.Content
		if len(preview) > 300 {
			preview = preview[:300] + "…"
		}
		fmt.Printf("\n⚠ агент хочет записать %s:\n%s\nРазрешить? [y/N] ", args.Path, preview)
		line, _ := in.ReadString('\n')
		return strings.EqualFold(strings.TrimSpace(line), "y")
	}
}

func main() {
	dir := flag.String("dir", ".", "рабочий каталог агента")
	steps := flag.Int("steps", 15, "лимит шагов")
	flag.Parse()
	task := strings.Join(flag.Args(), " ")
	if task == "" {
		task = "Посмотри, какие файлы в каталоге, и кратко опиши, что здесь лежит."
	}
	root, err := os.OpenRoot(*dir)
	if err != nil {
		log.Fatal(err)
	}
	defer root.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	h, err := harness.New(harness.Config{
		Model: llm.FromEnv(),
		System: "Ты агент, работающий с файлами в рабочем каталоге. Сначала смотри list_dir, " +
			"читай нужные файлы и только потом отвечай. Пути — относительные. " +
			// Маленькие модели (qwen3.5:2b) склонны пересказать результат первого
			// инструмента и закончить. Явное правило заметно помогает.
			"Если в задаче несколько шагов, выполни каждый вызовом инструмента; " +
			"не отвечай, пока не сделаны все. Отвечай по-русски кратко.",
		Tools: tools(root),
		// Без режима размышлений: на ноутбуке без GPU он растягивает каждый шаг на минуты.
		ReasoningEffort: "none",
		MaxSteps:        *steps,
		Approve:         approve(bufio.NewReader(os.Stdin)),
		OnEvent: func(e harness.Event) {
			switch e.Kind {
			case harness.EventToolStart:
				fmt.Printf("→ %s %s\n", e.Call.Name, e.Call.Args)
			case harness.EventToolEnd:
				if e.Error {
					fmt.Printf("  ✗ %s\n", firstLine(e.Text))
				}
			case harness.EventCompact:
				fmt.Println("  (история сжата)")
			}
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	res, err := h.Run(ctx, task)
	if err != nil {
		log.Fatalf("%v (шагов: %d)", err, res.Steps)
	}
	fmt.Printf("\n%s\n\n[шагов: %d, токенов: %d]\n", res.Answer, res.Steps, res.Usage.TotalTokens)
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	return s
}
