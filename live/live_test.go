package live

import (
	"bufio"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPublishAndOverflow(t *testing.T) {
	h := NewHub(1)
	a, _ := h.subscribe("a")
	defer h.unsubscribe(a)
	b, _ := h.subscribe("b")
	defer h.unsubscribe(b)
	if err := h.Publish("a", "bad\nname", nil); err == nil {
		t.Fatal("accepted invalid name")
	}
	if err := h.Publish("a", "changed", map[string]int{"v": 1}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-b.ch:
		t.Fatal("cross-scope event")
	default:
	}
	if err := h.Publish("a", "changed", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-a.done:
	default:
		t.Fatal("overflow did not disconnect")
	}
}
func TestSSESync(t *testing.T) {
	h := NewHub(1)
	server := httptest.NewServer(h.SSE("a"))
	defer server.Close()
	resp, err := server.Client().Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	line, err := bufio.NewReader(resp.Body).ReadString('\n')
	if err != nil || !strings.Contains(line, "event: sync") {
		t.Fatalf("sync: %q %v", line, err)
	}
}
