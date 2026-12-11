package tooldispatch

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

type weatherIn struct {
	City string `json:"city"`
}
type weatherOut struct {
	City  string  `json:"city"`
	TempC float64 `json:"temp_c"`
}

func TestRegistry(t *testing.T) {
	weather := NewTool("get_weather", "Погода в городе",
		map[string]any{"type": "object", "properties": map[string]any{"city": map[string]any{"type": "string"}}, "required": []string{"city"}},
		func(_ context.Context, in weatherIn) (weatherOut, error) { return weatherOut{in.City, -5}, nil })
	slow := NewTool("slow", "", nil, func(ctx context.Context, _ struct{}) (int, error) {
		<-ctx.Done()
		return 0, ctx.Err()
	})
	r := NewRegistry(20*time.Millisecond, weather, slow)

	res, isErr := r.Call(context.Background(), "get_weather", json.RawMessage(`{"city":"Москва"}`))
	if isErr || res != `{"city":"Москва","temp_c":-5}` {
		t.Fatalf("got %s (err=%v)", res, isErr)
	}
	if _, isErr := r.Call(context.Background(), "get_weather", json.RawMessage(`{"city":1}`)); !isErr {
		t.Fatal("want error for bad args")
	}
	if _, isErr := r.Call(context.Background(), "nope", nil); !isErr {
		t.Fatal("want error for unknown tool")
	}
	if _, isErr := r.Call(context.Background(), "slow", json.RawMessage(`{}`)); !isErr {
		t.Fatal("want timeout")
	}
}
