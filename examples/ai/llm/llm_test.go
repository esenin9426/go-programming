package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeServer имитирует OpenAI-совместимый сервер.
func fakeServer(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return &Client{BaseURL: srv.URL + "/v1", Model: "test-model", EmbedModel: "test-embed", HTTP: srv.Client()}
}

func TestChat(t *testing.T) {
	c := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("path = %s", r.URL.Path)
		}
		var req Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.Model != "test-model" || req.Stream {
			t.Errorf("model=%q stream=%v", req.Model, req.Stream)
		}
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"Привет"},"finish_reason":"stop"}],
			"usage":{"prompt_tokens":5,"completion_tokens":1,"total_tokens":6}}`)
	})
	res, err := c.Chat(context.Background(), Request{Messages: []Message{User("hi")}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Message.Content != "Привет" || res.FinishReason != "stop" || res.Usage.TotalTokens != 6 {
		t.Fatalf("got %+v", res)
	}
}

func TestChatStreamTextAndToolCalls(t *testing.T) {
	c := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		events := []string{
			`{"choices":[{"delta":{"role":"assistant","reasoning":"думаю"}}]}`,
			`{"choices":[{"delta":{"content":"При"}}]}`,
			`{"choices":[{"delta":{"content":"вет"}}]}`,
			// аргументы инструмента приходят кусками, как у vLLM и OpenAI
			`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"c1","type":"function","function":{"name":"get_weather","arguments":"{\"city\":"}}]}}]}`,
			`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"Казань\"}"}}]}}]}`,
			`{"choices":[{"delta":{"tool_calls":[{"index":1,"id":"c2","type":"function","function":{"name":"calc","arguments":"{}"}}]}}]}`,
			`{"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
			`{"choices":[],"usage":{"prompt_tokens":10,"completion_tokens":4,"total_tokens":14}}`,
			`[DONE]`,
		}
		for _, e := range events {
			fmt.Fprintf(w, "data: %s\n\n", e)
		}
	})
	s := c.ChatStream(context.Background(), Request{Messages: []Message{User("hi")}})
	var text, thoughts strings.Builder
	for ch := range s.Chunks() {
		text.WriteString(ch.Content)
		thoughts.WriteString(ch.Reasoning)
	}
	if err := s.Err(); err != nil {
		t.Fatal(err)
	}
	if text.String() != "Привет" || thoughts.String() != "думаю" {
		t.Fatalf("text=%q thoughts=%q", text.String(), thoughts.String())
	}
	res := s.Response()
	if res.FinishReason != "tool_calls" || res.Usage.TotalTokens != 14 || res.Message.Content != "Привет" {
		t.Fatalf("res = %+v", res)
	}
	if len(res.Message.ToolCalls) != 2 {
		t.Fatalf("tool calls = %+v", res.Message.ToolCalls)
	}
	tc := res.Message.ToolCalls[0]
	if tc.ID != "c1" || tc.Function.Name != "get_weather" || tc.Function.Arguments != `{"city":"Казань"}` {
		t.Fatalf("tool call 0 = %+v", tc)
	}
	if res.Message.ToolCalls[1].Function.Name != "calc" {
		t.Fatalf("tool call 1 = %+v", res.Message.ToolCalls[1])
	}
}

func TestStreamBreakClosesEarly(t *testing.T) {
	c := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		for range 100 {
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"x\"}}]}\n\n")
		}
	})
	s := c.ChatStream(context.Background(), Request{})
	n := 0
	for range s.Chunks() {
		n++
		if n == 3 {
			break
		}
	}
	if n != 3 || s.Err() != nil {
		t.Fatalf("n=%d err=%v", n, s.Err())
	}
}

func TestEmbed(t *testing.T) {
	c := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/embeddings" {
			t.Errorf("path = %s", r.URL.Path)
		}
		// индексы в обратном порядке: клиент должен расставить векторы по index
		fmt.Fprint(w, `{"data":[{"index":1,"embedding":[0,1]},{"index":0,"embedding":[1,0]}]}`)
	})
	vecs, err := c.Embed(context.Background(), []string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if vecs[0][0] != 1 || vecs[1][1] != 1 {
		t.Fatalf("vecs = %v", vecs)
	}
}

func TestAPIErrorAndRetry(t *testing.T) {
	calls := 0
	c := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 3 {
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`)
	})
	res, err := Retry(context.Background(), 5, func(ctx context.Context) (*Response, error) {
		return c.Chat(ctx, Request{})
	})
	if err != nil || res.Message.Content != "ok" || calls != 3 {
		t.Fatalf("res=%v err=%v calls=%d", res, err, calls)
	}

	bad := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `model "nope" not found`, http.StatusNotFound)
	})
	_, err = bad.Chat(context.Background(), Request{})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound || apiErr.Temporary() {
		t.Fatalf("err = %v", err)
	}
}
