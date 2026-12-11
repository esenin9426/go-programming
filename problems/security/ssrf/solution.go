// Package ssrf — HTTP-клиент, защищённый от SSRF.
//
// SSRF (server-side request forgery): сервис по просьбе пользователя
// скачивает URL (превью ссылки, вебхук, импорт картинки), а пользователь
// подсовывает http://169.254.169.254/ — адрес метаданных облака с
// ключами доступа — или http://localhost:6060/debug/pprof/.
//
// Проверять строку URL недостаточно: имя может указывать на внутренний IP
// через DNS, а между проверкой и запросом DNS-ответ может поменяться
// (DNS rebinding). Надёжно проверять IP в момент подключения — в
// net.Dialer.Control, после разрешения имени.
package ssrf

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

var ErrForbiddenAddr = errors.New("ssrf: адрес запрещён")

// Allowed — можно ли подключаться к этому адресу из интернет-сервиса.
func Allowed(a netip.Addr) bool {
	a = a.Unmap() // ::ffff:127.0.0.1 → 127.0.0.1
	switch {
	case !a.IsValid(),
		a.IsLoopback(),         // 127.0.0.0/8, ::1
		a.IsPrivate(),          // 10/8, 172.16/12, 192.168/16, fc00::/7
		a.IsLinkLocalUnicast(), // 169.254/16 — метаданные облаков
		a.IsLinkLocalMulticast(),
		a.IsMulticast(),
		a.IsUnspecified(): // 0.0.0.0 — на Linux это localhost
		return false
	}
	cgnat := netip.MustParsePrefix("100.64.0.0/10") // общий адрес провайдера, часто внутренняя сеть
	return !cgnat.Contains(a)
}

// NewClient возвращает клиент, который отказывается подключаться к
// внутренним адресам — в том числе после редиректа.
func NewClient(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
		Control: func(network, address string, _ syscall.RawConn) error {
			ap, err := netip.ParseAddrPort(address) // здесь уже IP, имя разрешено
			if err != nil {
				return err
			}
			if !Allowed(ap.Addr()) {
				return fmt.Errorf("%w: %s", ErrForbiddenAddr, ap.Addr())
			}
			return nil
		},
	}
	tr := &http.Transport{
		DialContext:         dialer.DialContext,
		Proxy:               nil, // прокси обошёл бы проверку адреса
		TLSHandshakeTimeout: 5 * time.Second,
		MaxIdleConns:        100,
	}
	return &http.Client{
		Transport: tr,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("ssrf: слишком много редиректов")
			}
			return nil // адрес после редиректа всё равно проверит Control
		},
	}
}
