// Package live provides process-local invalidation streams. Scope must be authorized by the caller.
package live

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sync"
	"time"

	"github.com/coder/websocket"
)

type event struct {
	Name   string          `json:"name"`
	Cursor uint64          `json:"cursor"`
	Data   json.RawMessage `json:"data"`
}
type Hub struct {
	mu   sync.Mutex
	seq  uint64
	size int
	subs map[*subscriber]struct{}
}
type subscriber struct {
	scope string
	ch    chan event
	done  chan struct{}
}

var eventName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

// NewHub bounds the number of pending events per subscriber.
func NewHub(queueSize int) *Hub {
	if queueSize < 1 {
		queueSize = 1
	}
	return &Hub{size: queueSize, subs: make(map[*subscriber]struct{})}
}

// Publish queues one JSON notification for the authorized scope.
func (h *Hub) Publish(scope, name string, payload any) error {
	if !eventName.MatchString(name) || name == "sync" {
		return fmt.Errorf("invalid event name %q", name)
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.seq++
	e := event{name, h.seq, data}
	for s := range h.subs {
		if s.scope == scope {
			select {
			case s.ch <- e:
			default:
				delete(h.subs, s)
				close(s.done)
			}
		}
	}
	return nil
}
func (h *Hub) subscribe(scope string) (*subscriber, uint64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := &subscriber{scope, make(chan event, h.size), make(chan struct{})}
	h.subs[s] = struct{}{}
	return s, h.seq
}
func (h *Hub) unsubscribe(s *subscriber) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.subs[s]; ok {
		delete(h.subs, s)
		close(s.done)
	}
}

// SSE streams one preauthorized scope until disconnect or request cancellation.
func (h *Hub) SSE(scope string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if _, ok := w.(http.Flusher); !ok {
			http.Error(w, "streaming unavailable", 500)
			return
		}
		s, cursor := h.subscribe(scope)
		defer h.unsubscribe(s)
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		rc := http.NewResponseController(w)
		write := func(v string) error {
			_ = rc.SetWriteDeadline(time.Now().Add(10 * time.Second))
			// Clear the deadline during idle time between heartbeats.
			defer rc.SetWriteDeadline(time.Time{})
			if _, err := fmt.Fprint(w, v); err != nil {
				return err
			}
			return rc.Flush()
		}
		if write(fmt.Sprintf("event: sync\ndata: {\"cursor\":%d}\n\n", cursor)) != nil {
			return
		}
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-r.Context().Done():
				return
			case <-s.done:
				return
			case e := <-s.ch:
				if write(fmt.Sprintf("id: %d\nevent: %s\ndata: %s\n\n", e.Cursor, e.Name, e.Data)) != nil {
					return
				}
			case <-ticker.C:
				if write(": keep-alive\n\n") != nil {
					return
				}
			}
		}
	})
}

// WebSocketOptions configures bounded client input and connection lifetime.
type WebSocketOptions struct {
	OriginPatterns  []string
	MaxMessageBytes int64
	Lifetime        time.Duration
	// OnMessage must respect cancellation and its ten-second deadline.
	OnMessage func(context.Context, []byte) (any, error)
}

// WebSocket serves one preauthorized scope with optional client messages.
func (h *Hub) WebSocket(scope string, opts WebSocketOptions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", 405)
			return
		}
		c, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: opts.OriginPatterns})
		if err != nil {
			return
		}
		defer c.CloseNow()
		limit := opts.MaxMessageBytes
		if limit <= 0 {
			limit = 64 << 10
		}
		c.SetReadLimit(limit)
		lifetime := opts.Lifetime
		if lifetime <= 0 {
			lifetime = 5 * time.Minute
		}
		ctx, cancel := context.WithTimeout(r.Context(), lifetime)
		defer cancel()
		s, cursor := h.subscribe(scope)
		defer h.unsubscribe(s)
		send := func(v any) error {
			b, err := json.Marshal(v)
			if err != nil {
				return err
			}
			wc, stop := context.WithTimeout(ctx, 10*time.Second)
			defer stop()
			return c.Write(wc, websocket.MessageText, b)
		}
		if send(event{"sync", cursor, json.RawMessage(`{}`)}) != nil {
			return
		}
		messages := make(chan []byte, 1)
		go func() {
			for {
				_, b, err := c.Read(ctx)
				if err != nil {
					cancel()
					return
				}
				select {
				case messages <- b:
				case <-ctx.Done():
					return
				}
			}
		}()
		for {
			select {
			case <-ctx.Done():
				return
			case <-s.done:
				return
			case e := <-s.ch:
				if send(e) != nil {
					return
				}
			case b := <-messages:
				if opts.OnMessage != nil {
					call, finish := context.WithTimeout(ctx, 10*time.Second)
					result, err := opts.OnMessage(call, b)
					finish()
					if err != nil {
						return
					}
					if result != nil {
						if send(result) != nil {
							return
						}
					}
				}
			}
		}
	})
}
