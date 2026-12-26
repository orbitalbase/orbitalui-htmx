package live

import (
	"bufio"
	"context"
	"encoding/json"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func awaitEmpty(t *testing.T, h *Hub) {
	t.Helper()
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end); {
		h.mu.Lock()
		empty := len(h.subs) == 0
		h.mu.Unlock()
		if empty {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("subscriber remained after disconnect")
}

func TestSocketLifetimeAndOrigin(t *testing.T) {
	h := NewHub(2)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	srv := httptest.NewServer(h.WebSocket("a", WebSocketOptions{
		OnMessage: func(ctx context.Context, data []byte) (any, error) { return json.RawMessage(data), nil },
	}))
	defer srv.Close()
	url := "ws" + strings.TrimPrefix(srv.URL, "http")
	if c, resp, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {"https://other.invalid"}}}); err == nil || resp == nil || resp.StatusCode != 403 {
		if c != nil {
			c.CloseNow()
		}
		t.Fatalf("bad origin response %v %v", resp, err)
	}
	c, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseNow()
	var msg event
	if err := wsjson.Read(ctx, c, &msg); err != nil || msg.Name != "sync" {
		t.Fatalf("sync %v: %v", msg, err)
	}
	if err := h.Publish("b", "hidden", 1); err != nil {
		t.Fatal(err)
	}
	if err := h.Publish("a", "changed", 2); err != nil {
		t.Fatal(err)
	}
	if err := wsjson.Read(ctx, c, &msg); err != nil || msg.Name != "changed" || string(msg.Data) != "2" {
		t.Fatalf("push %v: %v", msg, err)
	}
	if err := wsjson.Write(ctx, c, map[string]string{"name": "echo"}); err != nil {
		t.Fatal(err)
	}
	if err := wsjson.Read(ctx, c, &msg); err != nil || msg.Name != "echo" {
		t.Fatalf("echo %v: %v", msg, err)
	}
	c.CloseNow()
	awaitEmpty(t, h)
}

func TestStreamCancellationAndFrames(t *testing.T) {
	h := NewHub(2)
	srv := httptest.NewServer(h.SSE("a"))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL, nil)
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if err := h.Publish("a", "change", "multi\nline"); err != nil {
		t.Fatal(err)
	}
	rd := bufio.NewReader(resp.Body)
	for _, line := range []string{"event: sync", "data: {\"cursor\":0}", "", "id: 1", "event: change", `data: "multi\nline"`, ""} {
		if got, err := rd.ReadString('\n'); err != nil || got != line+"\n" {
			t.Fatalf("expected %q, got %q %v", line, got, err)
		}
	}
	cancel()
	awaitEmpty(t, h)
}
