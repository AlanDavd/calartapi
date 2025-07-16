package http

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"

	"github.com/alandavd/calart/calartapi/internal/domain"
)

type SSEBroker struct {
	clients map[chan domain.Alert]struct{}
	mu      sync.Mutex
}

func NewSSEBroker() *SSEBroker {
	return &SSEBroker{
		clients: make(map[chan domain.Alert]struct{}),
	}
}

func (b *SSEBroker) Subscribe() chan domain.Alert {
	ch := make(chan domain.Alert, 1)
	b.mu.Lock()
	b.clients[ch] = struct{}{}
	b.mu.Unlock()
	return ch
}

func (b *SSEBroker) Unsubscribe(ch chan domain.Alert) {
	b.mu.Lock()
	delete(b.clients, ch)
	close(ch)
	b.mu.Unlock()
}

func (b *SSEBroker) Publish(alert domain.Alert) {
	b.mu.Lock()
	for ch := range b.clients {
		select {
		case ch <- alert:
		default:
		}
	}
	b.mu.Unlock()
}

// SSEAlertsHandler implements the SSE endpoint
func (b *SSEBroker) SSEAlertsHandler(c *gin.Context) {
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

	alertCh := b.Subscribe()
	defer b.Unsubscribe(alertCh)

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
