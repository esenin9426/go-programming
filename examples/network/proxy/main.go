// Свой балансировщик нагрузки: reverse proxy с round-robin и health-check'ами —
// упрощённый аналог nginx upstream на сотне строк.
//
//	go run ./examples/network/proxy                    # демо: сам поднимет 3 бэкенда
//	for i in 1 2 3 4; do curl -s localhost:8092; done
//
//	go run ./examples/network/proxy -backends http://10.0.0.1:8080,http://10.0.0.2:8080
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/esenin9426/go-programming/problems/network/balancer"
)

type ctxKey struct{}

func main() {
	listen := flag.String("listen", ":8092", "адрес балансировщика")
	list := flag.String("backends", "", "адреса бэкендов через запятую; пусто — демо-бэкенды")
	flag.Parse()

	addrs := strings.Split(*list, ",")
	if *list == "" {
		addrs = startDemoBackends(3)
	}
	lb := balancer.New(addrs...)

	proxy := &httputil.ReverseProxy{
		// Rewrite (Go 1.20+) безопаснее старого Director: hop-by-hop заголовки
		// и X-Forwarded-For от клиента уже вычищены, а мы явно ставим свои.
		Rewrite: func(pr *httputil.ProxyRequest) {
			b := pr.In.Context().Value(ctxKey{}).(*balancer.Backend)
			target, _ := url.Parse(b.Addr)
			pr.SetURL(target)
			pr.SetXForwarded() // X-Forwarded-For/Host/Proto — бэкенд узнает настоящий IP клиента
		},
		// Бэкенд не ответил: помечаем упавшим и отдаём 502. Повтор запроса
		// на другой бэкенд безопасен только для идемпотентных методов.
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			b := r.Context().Value(ctxKey{}).(*balancer.Backend)
			b.SetAlive(false)
			slog.Warn("бэкенд недоступен", "addr", b.Addr, "err", err)
			http.Error(w, "bad gateway", http.StatusBadGateway)
		},
		Transport: &http.Transport{
			DialContext:         (&net.Dialer{Timeout: 2 * time.Second}).DialContext,
			MaxIdleConnsPerHost: 100, // переиспользуем соединения к бэкендам
			IdleConnTimeout:     90 * time.Second,
		},
	}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := lb.Next()
		if err != nil {
			http.Error(w, "нет живых бэкендов", http.StatusServiceUnavailable)
			return
		}
		proxy.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, b)))
	})

	go healthCheck(lb, 2*time.Second)
	slog.Info("балансировщик", "listen", *listen, "backends", addrs)
	srv := &http.Server{Addr: *listen, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
}

// healthCheck периодически опрашивает /healthz каждого бэкенда и возвращает
// в строй поднявшиеся.
func healthCheck(lb *balancer.RoundRobin, every time.Duration) {
	client := &http.Client{Timeout: time.Second}
	for range time.Tick(every) {
		for _, b := range lb.Backends() {
			resp, err := client.Get(b.Addr + "/healthz")
			ok := err == nil && resp.StatusCode == http.StatusOK
			if resp != nil {
				resp.Body.Close()
			}
			if ok != b.Alive() {
				slog.Info("бэкенд сменил состояние", "addr", b.Addr, "alive", ok)
			}
			b.SetAlive(ok)
		}
	}
}

// startDemoBackends поднимает n простых серверов на случайных портах.
func startDemoBackends(n int) []string {
	var addrs []string
	for i := range n {
		ln, err := net.Listen("tcp", "127.0.0.1:0") // порт 0 — выбрать свободный
		if err != nil {
			panic(err)
		}
		name := fmt.Sprintf("backend-%d", i+1)
		mux := http.NewServeMux()
		mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "ответил %s, клиент %s\n", name, r.Header.Get("X-Forwarded-For"))
		})
		srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
		go srv.Serve(ln)
		addrs = append(addrs, "http://"+ln.Addr().String())
	}
	return addrs
}
