package wsclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

type seen struct {
	mu     sync.Mutex
	header http.Header
}

func (s *seen) get() http.Header {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.header
}

// server accepts the upgrade only with the wanted bearer token and no Origin, like evacron.
func server(t *testing.T, wantToken string) (string, *seen) {
	t.Helper()
	s := &seen{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.header = r.Header.Clone()
		s.mu.Unlock()
		if r.Header.Get("Origin") != "" || r.Header.Get("Authorization") != "Bearer "+wantToken {
			http.Error(w, "refused", http.StatusUnauthorized)
			return
		}
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		c.Close(websocket.StatusNormalClosure, "")
	}))
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws", s
}

func ctx(t *testing.T) context.Context {
	c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return c
}

func TestConnect_SendsBearerAndNoOrigin(t *testing.T) {
	url, s := server(t, "tok-123")
	c := NewWSClient(url, " tok-123\n", nil)
	if err := c.Connect(ctx(t)); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer c.Close()
	h := s.get()
	if got := h.Get("Authorization"); got != "Bearer tok-123" {
		t.Fatalf("Authorization header = %q", got)
	}
	if _, ok := h["Origin"]; ok {
		t.Fatalf("Origin header was sent: %q", h.Get("Origin"))
	}
}

func TestConnect_WrongTokenRefused(t *testing.T) {
	url, _ := server(t, "right")
	if err := NewWSClient(url, "wrong", nil).Connect(ctx(t)); err == nil {
		t.Fatal("connect with the wrong token succeeded")
	}
}

func TestConnect_TokenErrorIsShownNotDialed(t *testing.T) {
	url, s := server(t, "x")
	msg := errors.New("evacron's token file was not found at P. Start evacron once to create it.")
	err := NewWSClient(url, "", nil).WithTokenError(msg).Connect(ctx(t))
	if err == nil || err.Error() != msg.Error() {
		t.Fatalf("Connect error = %v, want the token message", err)
	}
	if s.get() != nil {
		t.Fatal("client dialed although no token was loaded")
	}
}
