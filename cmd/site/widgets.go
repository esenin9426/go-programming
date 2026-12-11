package main

import (
	"bytes"
	"fmt"
	"go/parser"
	"go/token"
	"html"
	"os"
	"path/filepath"
	"strings"
)

// Интерактивные блоки уроков. Они вырезаются из Markdown до разбора и
// заменяются меткой-комментарием, а после разбора на место метки
// подставляется готовый HTML: так в HTML-блоке не ломаются пустые строки.
//
// Тест после урока:
//
//	```quiz
//	? Вопрос (Markdown; код — во вложенном блоке ~~~go … ~~~)
//	- неверный вариант
//	+ верный вариант (верных может быть несколько — тогда чекбоксы)
//	> пояснение, показывается после ответа
//	```
//
// Упражнение с автопроверкой: строка `@exercise basics/runes` — условие
// берётся из комментария пакета exercises/basics/runes/exercise.go.

func widgetMark(i int) string { return fmt.Sprintf("<!--widget:%d-->", i) }

func extractWidgets(root string, body []byte) ([]byte, []string, error) {
	var widgets []string
	var err error
	add := func(h string) []byte {
		widgets = append(widgets, h)
		return []byte("\n" + widgetMark(len(widgets)-1) + "\n")
	}
	body = quizBlock.ReplaceAllFunc(body, func(m []byte) []byte {
		src := quizBlock.FindSubmatch(m)[1]
		h, e := renderQuiz(string(src), len(widgets))
		if e != nil && err == nil {
			err = e
		}
		return add(h)
	})
	body = exerciseRe.ReplaceAllFunc(body, func(m []byte) []byte {
		name := string(exerciseRe.FindSubmatch(m)[1])
		h, e := renderExercise(root, name)
		if e != nil && err == nil {
			err = e
		}
		return add(h)
	})
	return body, widgets, err
}

type question struct {
	text    []string
	opts    []string
	correct []int
	explain []string
}

func parseQuiz(src string) ([]*question, error) {
	var qs []*question
	var cur *question
	inCode := false
	for _, line := range strings.Split(src, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "~~~") {
			inCode = !inCode
		}
		switch {
		case !inCode && strings.HasPrefix(line, "? "):
			cur = &question{text: []string{line[2:]}}
			qs = append(qs, cur)
		case cur == nil:
			if trim != "" {
				return nil, fmt.Errorf("quiz: текст до первого вопроса: %q", line)
			}
		case !inCode && (strings.HasPrefix(line, "+ ") || strings.HasPrefix(line, "- ")):
			if line[0] == '+' {
				cur.correct = append(cur.correct, len(cur.opts))
			}
			cur.opts = append(cur.opts, line[2:])
		case !inCode && strings.HasPrefix(line, "> "):
			cur.explain = append(cur.explain, line[2:])
		case len(cur.opts) == 0:
			// ~~~go превращаем в обычное ограждение: внутри quiz оно уже не конфликтует.
			if strings.HasPrefix(trim, "~~~") {
				line = strings.Replace(line, "~~~", "```", 1)
			}
			cur.text = append(cur.text, line)
		case trim != "":
			return nil, fmt.Errorf("quiz: непонятная строка после вариантов: %q", line)
		}
	}
	for _, q := range qs {
		if len(q.opts) < 2 || len(q.correct) == 0 {
			return nil, fmt.Errorf("quiz: у вопроса %q меньше двух вариантов или нет верного", q.text[0])
		}
	}
	if len(qs) == 0 {
		return nil, fmt.Errorf("quiz: пустой блок")
	}
	return qs, nil
}

// mdInline рендерит Markdown и снимает обёртку <p>, если абзац один.
func mdInline(src string) string {
	var b bytes.Buffer
	if err := md.Convert([]byte(src), &b); err != nil {
		return html.EscapeString(src)
	}
	s := strings.TrimSpace(b.String())
	if strings.HasPrefix(s, "<p>") && strings.HasSuffix(s, "</p>") && strings.Count(s, "<p>") == 1 {
		s = s[3 : len(s)-4]
	}
	return s
}

func renderQuiz(src string, id int) (string, error) {
	qs, err := parseQuiz(src)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(`<div class="quiz">`)
	for qi, q := range qs {
		kind := "radio"
		if len(q.correct) > 1 {
			kind = "checkbox"
		}
		correct := make([]string, len(q.correct))
		for i, c := range q.correct {
			correct[i] = fmt.Sprint(c)
		}
		fmt.Fprintf(&b, `<div class="q" data-correct="%s"><div class="q-text"><b>%d.</b> %s</div>`,
			strings.Join(correct, ","), qi+1, mdInline(strings.Join(q.text, "\n")))
		if kind == "checkbox" {
			b.WriteString(`<div class="q-hint">Несколько верных ответов</div>`)
		}
		b.WriteString(`<div class="q-opts">`)
		for oi, o := range q.opts {
			fmt.Fprintf(&b, `<label><input type="%s" name="q%d-%d" value="%d"> <span>%s</span></label>`, kind, id, qi, oi, mdInline(o))
		}
		b.WriteString(`</div><button type="button" class="q-check">Проверить</button> <span class="q-result"></span>`)
		if len(q.explain) > 0 {
			fmt.Fprintf(&b, `<div class="q-explain" hidden>%s</div>`, mdInline(strings.Join(q.explain, "\n")))
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`<div class="quiz-score"></div></div>`)
	return b.String(), nil
}

func renderExercise(root, name string) (string, error) {
	file := filepath.Join(root, "exercises", filepath.FromSlash(name), "exercise.go")
	src, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("exercise %s: %w", name, err)
	}
	f, err := parser.ParseFile(token.NewFileSet(), file, src, parser.ParseComments|parser.PackageClauseOnly)
	if err != nil {
		return "", fmt.Errorf("exercise %s: %w", name, err)
	}
	if f.Doc == nil {
		return "", fmt.Errorf("exercise %s: нет комментария пакета с условием", name)
	}
	doc := f.Doc.Text()
	title, rest, _ := strings.Cut(doc, "\n\n")
	title = strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(title, "Упражнение:")), ".")
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="exercise" data-ex="%s">`, html.EscapeString(name))
	fmt.Fprintf(&b, `<div class="ex-head"><span class="ex-label">Упражнение</span> <b>%s</b> <span class="ex-status">не проверено</span></div>`, mdInline(title))
	fmt.Fprintf(&b, `<div class="ex-body">%s</div>`, mdInline(rest))
	fmt.Fprintf(&b, `<div class="ex-run">Откройте <code>exercises/%s/exercise.go</code>, допишите код и запустите проверку: <code>go run ./cmd/check %s</code></div>`, name, name)
	b.WriteString(`</div>`)
	return b.String(), nil
}
