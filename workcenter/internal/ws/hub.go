package ws

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/workcenter/workcenter/internal/watcher"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Hub manages WebSocket connections and broadcasts events.
type Hub struct {
	mu      sync.RWMutex
	clients map[*websocket.Conn]struct{}
}

// NewHub creates a new WebSocket hub.
func NewHub() *Hub {
	return &Hub{
		clients: make(map[*websocket.Conn]struct{}),
	}
}

// HandleWS is the HTTP handler for WebSocket upgrade requests at /ws.
func (h *Hub) HandleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade error: %v", err)
		return
	}

	h.mu.Lock()
	h.clients[conn] = struct{}{}
	h.mu.Unlock()

	log.Printf("ws client connected (%d total)", h.ClientCount())

	// Read loop: drain messages, detect close
	go func() {
		defer func() {
			h.mu.Lock()
			delete(h.clients, conn)
			h.mu.Unlock()
			conn.Close()
			log.Printf("ws client disconnected (%d total)", h.ClientCount())
		}()
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()
}

// Broadcast sends a watcher event to all connected WebSocket clients.
// The event is flattened so that data fields are merged into the top level
// alongside type and team, matching the frontend's expected format.
func (h *Hub) Broadcast(ev watcher.Event) {
	msg, err := FlattenEvent(ev)
	if err != nil {
		log.Printf("ws marshal error: %v", err)
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for conn := range h.clients {
		if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			log.Printf("ws write error: %v", err)
			conn.Close()
		}
	}
}

// FlattenEvent merges Event.Data fields into a flat JSON object with type and team.
func FlattenEvent(ev watcher.Event) ([]byte, error) {
	flat := make(map[string]json.RawMessage)
	if len(ev.Data) > 0 {
		if err := json.Unmarshal(ev.Data, &flat); err != nil {
			return nil, err
		}
	}
	flat["type"], _ = json.Marshal(ev.Type)
	if ev.Team != "" {
		flat["team"], _ = json.Marshal(ev.Team)
	}
	return json.Marshal(flat)
}

// ClientCount returns the number of connected clients.
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}
