// Чат в браузере на WebSocket: сервер рассылает каждое сообщение всем вкладкам.
//
//	go run ./examples/network/wschat
//	open http://localhost:8091        # откройте в двух вкладках
package main

import (
	"context"
	_ "embed"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

//go:embed index.html
var indexHTML []byte

// message — то, что ходит по сокету в JSON.
type message struct {
	From string    `json:"from"`
	Text string    `json:"text"`
	At   time.Time `json:"at"`
}

// hub рассылает сообщения подписчикам. Каждый подписчик — канал с буфером:
// если клиент не успевает читать, его отключают, а не тормозят остальных.
type hub struct {
	mu   sync.Mutex
	subs map[chan message]struct{}
}

func (h *hub) subscribe() chan message {
	ch := make(chan message, 32)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

func (h *hub) unsubscribe(ch chan message) {
	h.mu.Lock()
	delete(h.subs, ch)
	h.mu.Unlock()
}

func (h *hub) publish(m message) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs {
		select {
		case ch <- m:
		default: // переполнен — пусть writer увидит закрытие и отключит клиента
			delete(h.subs, ch)
			close(ch)
		}
	}
}

func main() {
	h := &hub{subs: map[chan message]struct{}{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(indexHTML)
	})
	mux.HandleFunc("GET /ws", h.serveWS)
	slog.Info("чат: http://localhost:8091")
	srv := &http.Server{Addr: ":8091", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("server", "err", err)
	}
}

func (h *hub) serveWS(w http.ResponseWriter, r *http.Request) {
	// Accept проверяет Origin: подключиться можно только со страницы этого же сайта.
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return // Accept уже ответил клиенту ошибкой
	}
	defer conn.CloseNow()
	conn.SetReadLimit(4 << 10) // сообщение больше 4 КБ — разрыв соединения

	name := r.URL.Query().Get("name")
	if name == "" {
		name = "аноним"
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	sub := h.subscribe()
	defer h.unsubscribe(sub)

	// Писатель: из канала подписки — в сокет. Пинг раз в 30 секунд держит
	// соединение живым через прокси и выявляет «мёртвых» клиентов.
	go func() {
		defer cancel()
		ping := time.NewTicker(30 * time.Second)
		defer ping.Stop()
		for {
			select {
			case m, ok := <-sub:
				if !ok {
					conn.Close(websocket.StatusPolicyViolation, "клиент не успевает читать")
					return
				}
				wctx, wcancel := context.WithTimeout(ctx, 5*time.Second)
				err := wsjson.Write(wctx, conn, m)
				wcancel()
				if err != nil {
					return
				}
			case <-ping.C:
				if err := conn.Ping(ctx); err != nil {
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	h.publish(message{From: "сервер", Text: name + " подключился", At: time.Now()})
	// Читатель: из сокета — в hub.
	for {
		var in struct {
			Text string `json:"text"`
		}
		if err := wsjson.Read(ctx, conn, &in); err != nil {
			if websocket.CloseStatus(err) == -1 && !errors.Is(err, context.Canceled) {
				slog.Info("соединение оборвалось", "name", name, "err", err)
			}
			break
		}
		if in.Text != "" {
			h.publish(message{From: name, Text: in.Text, At: time.Now()})
		}
	}
	h.publish(message{From: "сервер", Text: name + " вышел", At: time.Now()})
}
