//go:build solution

package kvproto

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
)

type Store struct {
	mu sync.RWMutex
	m  map[string]string
}

func NewStore() *Store { return &Store{m: map[string]string{}} }

func Serve(conn net.Conn, s *Store) error {
	defer conn.Close()
	sc := bufio.NewScanner(conn)
	w := bufio.NewWriter(conn)
	reply := func(format string, a ...any) error {
		fmt.Fprintf(w, format+"\n", a...)
		return w.Flush()
	}
	for sc.Scan() {
		cmd, rest, _ := strings.Cut(sc.Text(), " ")
		var err error
		switch strings.ToUpper(cmd) {
		case "SET":
			key, val, ok := strings.Cut(rest, " ")
			if !ok || key == "" {
				err = reply("ERR нужно: SET ключ значение")
				break
			}
			s.mu.Lock()
			s.m[key] = val
			s.mu.Unlock()
			err = reply("OK")
		case "GET":
			s.mu.RLock()
			v, ok := s.m[rest]
			s.mu.RUnlock()
			if ok {
				err = reply("VALUE %s", v)
			} else {
				err = reply("NOT_FOUND")
			}
		case "DEL":
			s.mu.Lock()
			delete(s.m, rest)
			s.mu.Unlock()
			err = reply("OK")
		case "QUIT":
			return reply("BYE")
		default:
			err = reply("ERR неизвестная команда")
		}
		if err != nil {
			return err
		}
	}
	return sc.Err()
}
