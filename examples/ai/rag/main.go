// RAG «спроси курс» полностью на локальных моделях: индексирует уроки из
// content/, находит релевантные куски эмбеддингами Qwen3-Embedding и просит
// Qwen ответить только по ним, со ссылками на источники.
//
//	ollama pull qwen3-embedding:0.6b
//	ollama pull qwen3.5:2b
//	go run ./examples/ai/rag "Чем буферизованный канал отличается от небуферизованного?"
//	go run ./examples/ai/rag -dir content/02-concurrency "Чем буферизованный канал отличается от небуферизованного?"
//
// Векторы кэшируются в .cache/ по кускам — повторный запуск и прерванная
// индексация не пересчитывают уже готовое.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/esenin9426/go-programming/examples/ai/llm"
	"github.com/esenin9426/go-programming/problems/ai/chunker"
	"github.com/esenin9426/go-programming/problems/ai/cosine"
)

// Embedder превращает тексты в векторы. Интерфейс объявлен у потребителя:
// подойдёт llm.Client, фейк в тестах или другой провайдер.
type Embedder interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
}

type chunk struct {
	Source string    `json:"source"`
	Text   string    `json:"text"`
	Vec    []float32 `json:"vec"`
}

// Qwen3-Embedding обучена с инструкцией у запроса (документы — без неё):
// так поиск точнее на 1–5 %.
const queryInstruct = "Instruct: Given a question about the Go programming course, retrieve passages that answer it\nQuery: "

func loadChunks(dir string) ([]chunk, error) {
	var chunks []chunk
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".md" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		parts, err := chunker.Split(string(data), 200, 40)
		if err != nil {
			return err
		}
		for _, p := range parts {
			chunks = append(chunks, chunk{Source: path, Text: p})
		}
		return nil
	})
	return chunks, err
}

// buildIndex считает эмбеддинги кусков, которых ещё нет в кэше.
//
// Кэш — по куску, а не по всему корпусу: ключ — хэш модели и текста куска.
// Поменяли один урок — пересчитаются только его куски. Кэш сохраняется после
// каждой пачки, поэтому прерванная индексация (Ctrl+C, таймаут) продолжится
// с того же места. На ноутбуке без GPU это важно: весь курс — сотни кусков
// и десятки минут.
func buildIndex(ctx context.Context, emb Embedder, model, dir string) ([]chunk, error) {
	chunks, err := loadChunks(dir)
	if err != nil {
		return nil, err
	}
	cachePath := filepath.Join(".cache", "rag-vectors.json")
	cache := map[string][]float32{}
	if data, err := os.ReadFile(cachePath); err == nil {
		_ = json.Unmarshal(data, &cache) // испорченный кэш — просто считаем заново
	}
	key := func(text string) string {
		h := sha256.Sum256([]byte(model + "\x00" + text))
		return hex.EncodeToString(h[:16])
	}
	save := func() {
		if err := os.MkdirAll(".cache", 0o755); err != nil {
			return
		}
		if data, err := json.Marshal(cache); err == nil {
			_ = os.WriteFile(cachePath, data, 0o644)
		}
	}

	var todo []int // куски без вектора
	for i := range chunks {
		if v, ok := cache[key(chunks[i].Text)]; ok {
			chunks[i].Vec = v
		} else {
			todo = append(todo, i)
		}
	}
	if len(todo) == 0 {
		return chunks, nil
	}

	start := time.Now()
	const batch = 16 // эмбеддинги пачками — меньше HTTP-запросов
	for b := 0; b < len(todo); b += batch {
		ids := todo[b:min(b+batch, len(todo))]
		texts := make([]string, len(ids))
		for j, id := range ids {
			texts[j] = chunks[id].Text
		}
		// Таймаут на пачку, а не на всю индексацию: она может идти долго,
		// а зависший запрос всё равно нужно оборвать.
		bctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		vecs, err := emb.Embed(bctx, texts)
		cancel()
		if err != nil {
			save() // посчитанное не пропадёт
			return nil, err
		}
		for j, id := range ids {
			chunks[id].Vec = vecs[j]
			cache[key(texts[j])] = vecs[j]
		}
		save()
		done := b + len(ids)
		left := time.Since(start) / time.Duration(done) * time.Duration(len(todo)-done)
		fmt.Fprintf(os.Stderr, "\rиндексация: %d/%d, осталось ~%s   ", done, len(todo), left.Round(time.Second))
	}
	fmt.Fprintf(os.Stderr, "\nпроиндексировано %d кусков за %s\n", len(todo), time.Since(start).Round(time.Second))
	return chunks, nil
}

func main() {
	dir := flag.String("dir", "content", "что индексировать; для быстрой пробы — один модуль, например content/02-concurrency")
	flag.Parse()
	question := strings.Join(flag.Args(), " ")
	if question == "" {
		log.Fatal("задайте вопрос аргументом")
	}
	// Ctrl+C прерывает индексацию, а посчитанные векторы остаются в кэше.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	client := llm.FromEnv()

	index, err := buildIndex(ctx, client, client.EmbedModel, *dir)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute) // поиск и ответ
	defer cancel()
	qv, err := client.Embed(ctx, []string{queryInstruct + question})
	if err != nil {
		log.Fatal(err)
	}
	vecs := make([][]float32, len(index))
	for i, c := range index {
		vecs[i] = c.Vec
	}

	var docs strings.Builder
	for i, hit := range cosine.TopK(qv[0], vecs, 5) {
		c := index[hit.ID]
		fmt.Fprintf(&docs, "<doc id=\"%d\" source=\"%s\" score=\"%.3f\">\n%s\n</doc>\n", i+1, c.Source, hit.Score, c.Text)
	}

	temp := 0.2 // для ответов по документам нужна точность, а не фантазия
	stream := client.ChatStream(ctx, llm.Request{
		ReasoningEffort: "none",
		Temperature:     &temp,
		Messages: []llm.Message{
			llm.System("Ты отвечаешь ТОЛЬКО на русском языке, даже если документы на другом языке. " +
				"Отвечай только на основе документов в <docs>. " +
				"Указывай номера документов в квадратных скобках, например [2]. Если ответа в документах нет — так и скажи."),
			llm.User("<docs>\n" + docs.String() + "</docs>\n\nВопрос: " + question),
		},
	})
	for chunk := range stream.Chunks() {
		fmt.Print(chunk.Content)
	}
	fmt.Println()
	if err := stream.Err(); err != nil {
		log.Fatal(err)
	}
}
