// Чат поверх «голого» TCP: каждая строка, отправленная клиентом, рассылается
// всем остальным. Подключиться можно любым TCP-клиентом:
//
//	go run ./examples/network/tcpchat
//	nc localhost 9000          # в двух-трёх терминалах
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"
)

// hub хранит подключённых клиентов и рассылает им сообщения.
type hub struct {
	mu      sync.Mutex
	clients map[*client]struct{}
}

type client struct {
	name string
	out  chan string // очередь исходящих сообщений: медленный клиент не тормозит остальных
}

func (h *hub) join(c *client) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
}

func (h *hub) leave(c *client) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
	close(c.out)
}

func (h *hub) broadcast(from *client, msg string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		if c == from {
			continue
		}
		select {
		case c.out <- msg:
		default: // очередь клиента переполнена — сообщение для него теряем, а не блокируем всех
		}
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	ln, err := net.Listen("tcp", ":9000")
	if err != nil {
		slog.Error("listen", "err", err)
		os.Exit(1)
	}
	slog.Info("чат слушает", "addr", ln.Addr())
	go func() { <-ctx.Done(); ln.Close() }() // Ctrl+C → Accept вернёт ошибку

	h := &hub{clients: map[*client]struct{}{}}
	var wg sync.WaitGroup
	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				break
			}
			slog.Warn("accept", "err", err)
			continue
		}
		wg.Go(func() { serve(ctx, h, conn) })
	}
	slog.Info("останавливаемся, ждём клиентов")
	wg.Wait()
}

func serve(ctx context.Context, h *hub, conn net.Conn) {
	defer conn.Close()
	c := &client{name: conn.RemoteAddr().String(), out: make(chan string, 16)}
	h.join(c)
	defer h.leave(c)

	// Писатель: отдельная горутина, чтобы чтение и запись не мешали друг другу.
	go func() {
		for msg := range c.out {
			conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if _, err := fmt.Fprintln(conn, msg); err != nil {
				return
			}
		}
	}()
	// При остановке сервера будим заблокированный Read.
	stop := context.AfterFunc(ctx, func() { conn.SetReadDeadline(time.Now()) })
	defer stop()

	fmt.Fprintf(conn, "Привет, %s! Пишите сообщения, /quit — выход.\n", c.name)
	h.broadcast(c, c.name+" вошёл в чат")

	sc := bufio.NewScanner(conn)
	for {
		// Таймаут простоя: клиент молчит 5 минут — отключаем.
		conn.SetReadDeadline(time.Now().Add(5 * time.Minute))
		if !sc.Scan() {
			break
		}
		line := strings.TrimSpace(sc.Text())
		if line == "/quit" {
			break
		}
		if line != "" {
			h.broadcast(c, c.name+": "+line)
		}
	}
	h.broadcast(c, c.name+" вышел")
}
