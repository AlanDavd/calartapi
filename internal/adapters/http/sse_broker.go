package http

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"

	"github.com/alandavd/calart/calartapi/internal/domain"
)

type SSEBroker struct {
	clients map[string]map[chan domain.Alert]struct{} // userID -> set of channels
	mu      sync.Mutex
}

func NewSSEBroker() *SSEBroker {
	return &SSEBroker{
		clients: make(map[string]map[chan domain.Alert]struct{}),
	}
}

func (b *SSEBroker) Subscribe(userID string) chan domain.Alert {
	ch := make(chan domain.Alert, 1)
	b.mu.Lock()
	if b.clients[userID] == nil {
		b.clients[userID] = make(map[chan domain.Alert]struct{})
	}
	b.clients[userID][ch] = struct{}{}
	b.mu.Unlock()
	return ch
}

func (b *SSEBroker) Unsubscribe(userID string, ch chan domain.Alert) {
	b.mu.Lock()
	if b.clients[userID] != nil {
		delete(b.clients[userID], ch)
		if len(b.clients[userID]) == 0 {
			delete(b.clients, userID)
		}
	}
	close(ch)
	b.mu.Unlock()
}

func (b *SSEBroker) Publish(alert domain.Alert) {
	b.mu.Lock()
	for ch := range b.clients[alert.UserID.String()] {
		select {
		case ch <- alert:
		default:
		}
	}
	b.mu.Unlock()
}

// SSEAlertsHandler implements the SSE endpoint
func (b *SSEBroker) SSEAlertsHandler(c *gin.Context) {
	userID := c.Param("id") // Replace with real auth in production!
	if userID == "" {
		c.String(http.StatusBadRequest, "Missing user_id")
		return
	}
	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.String(http.StatusInternalServerError, "Streaming unsupported")
		return
	}
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Access-Control-Allow-Origin", "http://127.0.0.1:3000")
	c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
	c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")

	alertCh := b.Subscribe(userID)
	defer b.Unsubscribe(userID, alertCh)

	notify := c.Writer.CloseNotify()
	for {
		select {
		case alert := <-alertCh:
			data, _ := json.Marshal(alert)
			c.Writer.Write([]byte("data: " + string(data) + "\n\n"))
			flusher.Flush()
		case <-notify:
			return
		}
	}
}
