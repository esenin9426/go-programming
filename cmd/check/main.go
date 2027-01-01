// Команда check проверяет упражнения курса: запускает тесты модуля
// exercises/, печатает таблицу прогресса и сохраняет результат в
// .cache/progress.json — его показывает локальный сайт курса.
//
//	go run ./cmd/check                # все упражнения
//	go run ./cmd/check basics         # упражнения модуля
//	go run ./cmd/check basics/runes   # одно упражнение с выводом ошибок
//	go run ./cmd/check -race          # с детектором гонок
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const modulePath = "github.com/esenin9426/go-programming/exercises/"

// todoMarker — текст паники в заготовках. Упражнение с ним считается «не начатым».
const todoMarker = "TODO: реализуйте"

// event — строка вывода `go test -json` (см. go doc test2json).
type event struct {
	Action     string
	Package    string
	ImportPath string // у событий сборки (build-output, build-fail)
	Test       string
	Output     string
}

type result struct {
	status string // pass, fail, todo
	output []string
}

func main() {
	race := flag.Bool("race", false, "запускать тесты с детектором гонок")
	root := flag.String("root", ".", "корень курса")
	verbose := flag.Bool("v", false, "показывать вывод упавших тестов, даже если проверяются все упражнения")
	flag.Parse()

	target := "./..."
	if flag.NArg() > 0 {
		// Принимаем и "basics/runes", и путь из корня курса "exercises/basics/runes".
		name := strings.Trim(filepath.ToSlash(flag.Arg(0)), "/")
		name = strings.TrimPrefix(strings.TrimPrefix(name, "./"), "exercises/")
		target = "./" + name + "/..."
	}
	args := []string{"test", "-json", "-count=1"}
	if *race {
		args = append(args, "-race")
	}
	args = append(args, target)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = filepath.Join(*root, "exercises")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		fatal(err)
	}
	if err := cmd.Start(); err != nil {
		fatal(err)
	}

	res := map[string]*result{}
	get := func(pkg string) *result {
		name := strings.TrimPrefix(pkg, modulePath)
		r := res[name]
		if r == nil {
			r = &result{}
			res[name] = r
		}
		return r
	}
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var e event
		if json.Unmarshal(sc.Bytes(), &e) != nil {
			continue
		}
		pkg := e.Package
		if pkg == "" {
			pkg = e.ImportPath
		}
		if !strings.HasPrefix(pkg, modulePath) {
			continue
		}
		pkg, _, _ = strings.Cut(pkg, " ") // "pkg [pkg.test]" у ошибок сборки
		r := get(pkg)
		switch e.Action {
		case "output", "build-output":
			r.output = append(r.output, e.Output)
		case "pass", "fail":
			if e.Test == "" && r.status == "" {
				r.status = e.Action
			}
		case "build-fail":
			r.status = "fail"
		}
	}
	_ = cmd.Wait() // код выхода не важен: упавшие тесты — нормальная ситуация

	if len(res) == 0 {
		fmt.Fprintf(os.Stderr, "упражнения не найдены (%s)\n%s", target, stderr.String())
		os.Exit(2)
	}
	for _, r := range res {
		if r.status == "" {
			r.status = "fail" // пакет не собрался, итог не пришёл
		}
		if r.status == "fail" && strings.Contains(strings.Join(r.output, ""), todoMarker) {
			r.status = "todo"
		}
	}
	// Ошибки сборки без пакета (например, синтаксис) go пишет в stderr.
	if s := strings.TrimSpace(stderr.String()); s != "" {
		fmt.Fprintln(os.Stderr, s)
	}

	names := make([]string, 0, len(res))
	for n := range res {
		names = append(names, n)
	}
	slices.Sort(names)
	icon := map[string]string{"pass": "✓", "fail": "✗", "todo": "○"}
	label := map[string]string{"pass": "решено", "fail": "есть ошибки", "todo": "не начато"}
	single := len(names) == 1
	solved := 0
	group := ""
	for _, n := range names {
		r := res[n]
		mod, _, _ := strings.Cut(n, "/")
		if mod != group {
			group = mod
			fmt.Printf("\n%s\n", mod)
		}
		fmt.Printf("  %s %-32s %s\n", icon[r.status], n, label[r.status])
		if r.status == "pass" {
			solved++
		}
		if r.status == "fail" && (single || *verbose) {
			printFailure(r.output)
		}
	}
	fmt.Printf("\nРешено %d из %d.", solved, len(names))
	if !single && solved < len(names) {
		fmt.Print(" Подробности по одному упражнению: go run ./cmd/check модуль/имя")
	}
	fmt.Println()

	if err := saveProgress(*root, res); err != nil {
		fmt.Fprintln(os.Stderr, "не удалось сохранить прогресс:", err)
	}
	for _, r := range res {
		if r.status != "pass" {
			os.Exit(1)
		}
	}
}

// printFailure печатает вывод упавших тестов без служебных строк.
func printFailure(lines []string) {
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "=== RUN") || strings.HasPrefix(t, "=== PAUSE") ||
			strings.HasPrefix(t, "=== CONT") || strings.HasPrefix(t, "--- PASS") ||
			t == "FAIL" || t == "PASS" || strings.HasPrefix(t, "FAIL\t") || strings.HasPrefix(t, "ok ") {
			continue
		}
		fmt.Print("      ", strings.TrimRight(l, "\n"), "\n")
	}
}

// saveProgress дополняет .cache/progress.json: проверка одного упражнения
// не стирает результаты остальных.
func saveProgress(root string, res map[string]*result) error {
	path := filepath.Join(root, ".cache", "progress.json")
	var p struct {
		Updated   time.Time         `json:"updated"`
		Exercises map[string]string `json:"exercises"`
	}
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &p) // испорченный файл просто перезапишем
	}
	if p.Exercises == nil {
		p.Exercises = map[string]string{}
	}
	for n, r := range res {
		p.Exercises[n] = r.status
	}
	p.Updated = time.Now()
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(2)
}
