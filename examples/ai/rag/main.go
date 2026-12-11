// RAG «спроси курс» полностью на локальных моделях: индексирует уроки из
// content/, находит релевантные куски эмбеддингами Qwen3-Embedding и просит
// Qwen ответить только по ним, со ссылками на источники.
//
//	ollama pull qwen3-embedding:0.6b
//	ollama pull qwen3.5:4b
//	go run ./examples/ai/rag "Чем буферизованный канал отличается от небуферизованного?"
//
// Индекс кэшируется в .cache/ — повторный запуск не пересчитывает эмбеддинги.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kortony/go-programming/examples/ai/llm"
	"github.com/kortony/go-programming/problems/ai/chunker"
	"github.com/kortony/go-programming/problems/ai/cosine"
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

func buildIndex(ctx context.Context, emb Embedder, model, dir string) ([]chunk, error) {
	chunks, err := loadChunks(dir)
	if err != nil {
		return nil, err
	}
	// Ключ кэша — модель и содержимое всех кусков: изменили урок → индекс пересчитается.
	h := sha256.New()
	h.Write([]byte(model))
	for _, c := range chunks {
		h.Write([]byte(c.Source + "\x00" + c.Text + "\x00"))
	}
	cache := filepath.Join(".cache", "rag-"+hex.EncodeToString(h.Sum(nil))[:16]+".json")
	if data, err := os.ReadFile(cache); err == nil {
		var cached []chunk
		if json.Unmarshal(data, &cached) == nil {
			return cached, nil
		}
	}

	start := time.Now()
	const batch = 32 // эмбеддинги пачками — меньше HTTP-запросов
	for i := 0; i < len(chunks); i += batch {
		end := min(i+batch, len(chunks))
		texts := make([]string, 0, end-i)
		for _, c := range chunks[i:end] {
			texts = append(texts, c.Text)
		}
		vecs, err := emb.Embed(ctx, texts)
		if err != nil {
			return nil, err
		}
		for j, v := range vecs {
			chunks[i+j].Vec = v
		}
		fmt.Fprintf(os.Stderr, "\rиндексация: %d/%d", end, len(chunks))
	}
	fmt.Fprintf(os.Stderr, " за %s\n", time.Since(start).Round(time.Second))

	if err := os.MkdirAll(".cache", 0o755); err == nil {
		if data, err := json.Marshal(chunks); err == nil {
			_ = os.WriteFile(cache, data, 0o644)
		}
	}
	return chunks, nil
}

func main() {
	question := strings.Join(os.Args[1:], " ")
	if question == "" {
		log.Fatal("задайте вопрос аргументом")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	client := llm.FromEnv()

	index, err := buildIndex(ctx, client, client.EmbedModel, "content")
	if err != nil {
		log.Fatal(err)
	}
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
