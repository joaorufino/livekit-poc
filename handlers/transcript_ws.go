package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// TranscriptWSHandler manages WebSocket connections for transcript updates
type TranscriptWSHandler struct {
	upgrader websocket.Upgrader
	// Room-based connections for broadcasting transcripts
	rooms map[string]*TranscriptRoom
	mu    sync.RWMutex
}

// TranscriptRoom manages connections and state for a specific room
type TranscriptRoom struct {
	connections map[*websocket.Conn]*TranscriptClient
	history     []TranscriptMessage
	mu          sync.RWMutex
}

// TranscriptClient represents a connected client
type TranscriptClient struct {
	conn     *websocket.Conn
	send     chan TranscriptMessage
	room     string
	clientID string
}

// NewTranscriptWSHandler creates a new transcript WebSocket handler
func NewTranscriptWSHandler() *TranscriptWSHandler {
	return &TranscriptWSHandler{
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				// In production, validate origin properly
				return true
			},
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
		rooms: make(map[string]*TranscriptRoom),
	}
}

// TranscriptMessage represents a transcript update message
type TranscriptMessage struct {
	Type      string                 `json:"type"`
	Speaker   string                 `json:"speaker,omitempty"`
	Text      string                 `json:"text,omitempty"`
	IsFinal   bool                   `json:"is_final,omitempty"`
	Status    string                 `json:"status,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	MessageID string                 `json:"message_id,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

// HandleTranscriptWS handles WebSocket connections for transcript updates
func (h *TranscriptWSHandler) HandleTranscriptWS(w http.ResponseWriter, r *http.Request) {
	// Extract room name from path: /ws/transcript/{room}
	roomName := r.URL.Path[len("/ws/transcript/"):]
	if roomName == "" {
		http.Error(w, "room name required", http.StatusBadRequest)
		return
	}

	// Upgrade to WebSocket
	ws, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	// Create client
	client := &TranscriptClient{
		conn:     ws,
		send:     make(chan TranscriptMessage, 256),
		room:     roomName,
		clientID: generateClientID(),
	}

	// Get or create room
	room := h.getOrCreateRoom(roomName)

	// Add client to room
	room.addClient(client)

	// Send connection confirmation and history
	client.sendConnectionInfo(room.getHistory())

	// Start client goroutines
	go client.writePump()
	go client.readPump(h, room)
}

// HandleLiveKitDataProxy proxies LiveKit data messages to WebSocket clients
func (h *TranscriptWSHandler) HandleLiveKitDataProxy(w http.ResponseWriter, r *http.Request) {
	// Extract room name from path: /api/transcript/{room}/proxy
	roomName := ""
	path := r.URL.Path
	if len(path) > len("/api/transcript/") {
		parts := path[len("/api/transcript/"):]
		if idx := len(parts); idx > 0 {
			roomName = parts
			if proxyIdx := len(roomName) - len("/proxy"); proxyIdx > 0 && roomName[proxyIdx:] == "/proxy" {
				roomName = roomName[:proxyIdx]
			}
		}
	}

	if roomName == "" {
		http.Error(w, "room name required", http.StatusBadRequest)
		return
	}

	var payload struct {
		Topic   string          `json:"topic"`
		Data    json.RawMessage `json:"data"`
		Speaker string          `json:"speaker"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}

	// Parse the data based on topic
	if payload.Topic == "transcripts" || payload.Topic == "agent-transcripts" {
		var transcriptData map[string]interface{}
		if err := json.Unmarshal(payload.Data, &transcriptData); err != nil {
			http.Error(w, "invalid transcript data", http.StatusBadRequest)
			return
		}

		// Create transcript message
		msg := TranscriptMessage{
			Type:      getStringValue(transcriptData, "type"),
			Speaker:   getStringValue(transcriptData, "speaker"),
			Text:      getStringValue(transcriptData, "text"),
			IsFinal:   getBoolValue(transcriptData, "is_final"),
			Status:    getStringValue(transcriptData, "status"),
			Timestamp: time.Now(),
			Data:      transcriptData,
		}

		// Broadcast to room
		h.BroadcastToRoom(roomName, msg)
	}

	// Send success response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "processed"})
}

// BroadcastToRoom sends a message to all clients in a room
func (h *TranscriptWSHandler) BroadcastToRoom(roomName string, msg TranscriptMessage) {
	h.mu.RLock()
	room, exists := h.rooms[roomName]
	h.mu.RUnlock()

	if !exists {
		return
	}

	room.broadcast(msg)
}

// getOrCreateRoom gets an existing room or creates a new one
func (h *TranscriptWSHandler) getOrCreateRoom(roomName string) *TranscriptRoom {
	h.mu.Lock()
	defer h.mu.Unlock()

	if room, exists := h.rooms[roomName]; exists {
		return room
	}

	room := &TranscriptRoom{
		connections: make(map[*websocket.Conn]*TranscriptClient),
		history:     make([]TranscriptMessage, 0, 100),
	}
	h.rooms[roomName] = room

	log.Printf("Created transcript room: %s", roomName)
	return room
}

// TranscriptRoom methods

func (r *TranscriptRoom) addClient(client *TranscriptClient) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.connections[client.conn] = client
	log.Printf("Client %s joined room %s (total: %d)", client.clientID, client.room, len(r.connections))
}

func (r *TranscriptRoom) removeClient(client *TranscriptClient) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.connections[client.conn]; exists {
		delete(r.connections, client.conn)
		close(client.send)
		log.Printf("Client %s left room %s (remaining: %d)", client.clientID, client.room, len(r.connections))
	}
}

func (r *TranscriptRoom) broadcast(msg TranscriptMessage) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Add to history if it's a transcript message
	if msg.Type == "user_speech" || msg.Type == "agent_speech" {
		r.history = append(r.history, msg)
		// Keep only last 100 messages
		if len(r.history) > 100 {
			r.history = r.history[len(r.history)-100:]
		}
	}

	// Send to all clients
	for _, client := range r.connections {
		select {
		case client.send <- msg:
		default:
			// Client's send channel is full, skip
			log.Printf("Client %s send buffer full, skipping message", client.clientID)
		}
	}
}

func (r *TranscriptRoom) getHistory() []TranscriptMessage {
	r.mu.RLock()
	defer r.mu.RUnlock()

	history := make([]TranscriptMessage, len(r.history))
	copy(history, r.history)
	return history
}

// TranscriptClient methods

func (c *TranscriptClient) sendConnectionInfo(history []TranscriptMessage) {
	// Send connection confirmation
	msg := TranscriptMessage{
		Type:      "connection",
		Status:    "connected",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"client_id": c.clientID,
			"room":      c.room,
		},
	}
	c.send <- msg

	// Send history if available
	if len(history) > 0 {
		historyMsg := TranscriptMessage{
			Type:      "history",
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"messages": history,
				"count":    len(history),
			},
		}
		c.send <- historyMsg
	}
}

func (c *TranscriptClient) readPump(h *TranscriptWSHandler, room *TranscriptRoom) {
	defer func() {
		room.removeClient(c)
		c.conn.Close()
	}()

	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		var msg json.RawMessage
		if err := c.conn.ReadJSON(&msg); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error for client %s: %v", c.clientID, err)
			}
			break
		}

		// Handle client messages (like requesting history, etc.)
		var clientMsg map[string]interface{}
		if err := json.Unmarshal(msg, &clientMsg); err == nil {
			c.handleClientMessage(clientMsg, room)
		}
	}
}

func (c *TranscriptClient) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.conn.WriteJSON(message); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *TranscriptClient) handleClientMessage(msg map[string]interface{}, room *TranscriptRoom) {
	msgType, _ := msg["type"].(string)

	switch msgType {
	case "ping":
		// Send pong
		pongMsg := TranscriptMessage{
			Type:      "pong",
			Timestamp: time.Now(),
		}
		c.send <- pongMsg

	case "request_history":
		// Send full history
		history := room.getHistory()
		historyMsg := TranscriptMessage{
			Type:      "history",
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"messages": history,
				"count":    len(history),
			},
		}
		c.send <- historyMsg

	case "clear_history":
		// Clear history (if authorized)
		// In production, check permissions
		room.mu.Lock()
		room.history = room.history[:0]
		room.mu.Unlock()

		// Notify all clients
		clearMsg := TranscriptMessage{
			Type:      "history_cleared",
			Timestamp: time.Now(),
		}
		room.broadcast(clearMsg)
	}
}

// HandleRoomStatus handles requests for room status
func (h *TranscriptWSHandler) HandleRoomStatus(w http.ResponseWriter, r *http.Request) {
	// Extract room name from path
	roomName := ""
	path := r.URL.Path
	if len(path) > len("/api/transcript/") {
		parts := path[len("/api/transcript/"):]
		if statusIdx := len(parts) - len("/status"); statusIdx > 0 && parts[statusIdx:] == "/status" {
			roomName = parts[:statusIdx]
		}
	}

	if roomName == "" {
		http.Error(w, "room name required", http.StatusBadRequest)
		return
	}

	h.mu.RLock()
	room, exists := h.rooms[roomName]
	h.mu.RUnlock()

	response := map[string]interface{}{
		"room":   roomName,
		"exists": exists,
	}

	if exists {
		room.mu.RLock()
		response["clients"] = len(room.connections)
		response["history_count"] = len(room.history)
		room.mu.RUnlock()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Helper functions

func generateClientID() string {
	return fmt.Sprintf("client_%d", time.Now().UnixNano())
}

func getStringValue(m map[string]interface{}, key string) string {
	if val, ok := m[key].(string); ok {
		return val
	}
	return ""
}

func getBoolValue(m map[string]interface{}, key string) bool {
	if val, ok := m[key].(bool); ok {
		return val
	}
	return false
}
