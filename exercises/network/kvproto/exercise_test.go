package kvproto

import (
	"bufio"
	"fmt"
	"net"
	"sync"
	"testing"
)

type client struct {
	conn net.Conn
	r    *bufio.Reader
	done chan error
}

func dial(t *testing.T, s *Store) *client {
	t.Helper()
	srv, cli := net.Pipe()
	c := &client{conn: cli, r: bufio.NewReader(cli), done: make(chan error, 1)}
	go func() { c.done <- Serve(srv, s) }()
	return c
}

func (c *client) cmd(t *testing.T, line string) string {
	t.Helper()
	if _, err := fmt.Fprintf(c.conn, "%s\n", line); err != nil {
		t.Fatalf("запись %q: %v", line, err)
	}
	resp, err := c.r.ReadString('\n')
	if err != nil {
		t.Fatalf("ответ на %q: %v", line, err)
	}
	return resp[:len(resp)-1]
}

func TestProtocol(t *testing.T) {
	c := dial(t, NewStore())
	for _, step := range [][2]string{
		{"GET name", "NOT_FOUND"},
		{"SET name Иван Петров", "OK"},
		{"GET name", "VALUE Иван Петров"},
		{"DEL name", "OK"},
		{"GET name", "NOT_FOUND"},
		{"DEL missing", "OK"},
		{"PING", "ERR неизвестная команда"},
		{"QUIT", "BYE"},
	} {
		if got := c.cmd(t, step[0]); got != step[1] {
			t.Fatalf("%s → %q, want %q", step[0], got, step[1])
		}
	}
	if err := <-c.done; err != nil {
		t.Fatalf("Serve после QUIT вернул %v", err)
	}
}

func TestClientClose(t *testing.T) {
	c := dial(t, NewStore())
	c.cmd(t, "SET a 1")
	c.conn.Close()
	if err := <-c.done; err != nil {
		t.Fatalf("Serve после закрытия клиентом вернул %v", err)
	}
}

func TestSharedStoreConcurrent(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			c := dial(t, s)
			defer c.conn.Close()
			// t.Fatal нельзя вызывать из чужой горутины, поэтому здесь t.Error.
			fmt.Fprintf(c.conn, "SET k%d v\n", i)
			if resp, err := c.r.ReadString('\n'); err != nil || resp != "OK\n" {
				t.Errorf("SET k%d → %q, %v", i, resp, err)
			}
		})
	}
	wg.Wait()
	c := dial(t, s)
	defer c.conn.Close()
	if got := c.cmd(t, "GET k19"); got != "VALUE v" {
		t.Fatalf("хранилище не общее: %q", got)
	}
}
