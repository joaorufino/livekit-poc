package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

type WebSocketHandler struct {
	upgrader websocket.Upgrader
	rooms    map[string]*Room
	mu       sync.RWMutex
}

type Room struct {
	Name    string
	Clients map[*Client]bool
	mu      sync.RWMutex
}

type Client struct {
	conn     *websocket.Conn
	room     *Room
	identity string
	send     chan []byte
}

type Message struct {
	Type    string          `json:"type"`
	Room    string          `json:"room,omitempty"`
	Sender  string          `json:"sender,omitempty"`
	Content json.RawMessage `json:"content,omitempty"`
}

func NewWebSocketHandler() *WebSocketHandler {
	return &WebSocketHandler{
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins in development
			},
		},
		rooms: make(map[string]*Room),
	}
}

func (h *WebSocketHandler) HandleRoomWS(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	roomName := r.URL.Query().Get("room")
	identity := r.URL.Query().Get("identity")

	if roomName == "" {
		log.Println("Room name is required")
		return
	}

	// Get or create room
	h.mu.Lock()
	room, exists := h.rooms[roomName]
	if !exists {
		room = &Room{
			Name:    roomName,
			Clients: make(map[*Client]bool),
		}
		h.rooms[roomName] = room
	}
	h.mu.Unlock()

	// Create client
	client := &Client{
		conn:     conn,
		room:     room,
		identity: identity,
		send:     make(chan []byte, 256),
	}

	// Register client
	room.mu.Lock()
	room.Clients[client] = true
	room.mu.Unlock()

	// Notify others of new participant
	h.broadcastToRoom(room, Message{
		Type:   "participant_joined",
		Sender: identity,
	}, client)

	// Start client goroutines
	go client.writePump()
	client.readPump(h)

	// Cleanup on disconnect
	room.mu.Lock()
	delete(room.Clients, client)
	room.mu.Unlock()

	// Notify others of participant leaving
	h.broadcastToRoom(room, Message{
		Type:   "participant_left",
		Sender: identity,
	}, nil)

	// Clean up empty rooms
	h.mu.Lock()
	if len(room.Clients) == 0 {
		delete(h.rooms, roomName)
	}
	h.mu.Unlock()
}

func (h *WebSocketHandler) HandleChatWS(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	roomName := r.URL.Query().Get("room")
	identity := r.URL.Query().Get("identity")

	if roomName == "" {
		log.Println("Room name is required")
		return
	}

	// Get or create room
	h.mu.Lock()
	room, exists := h.rooms[roomName]
	if !exists {
		room = &Room{
			Name:    roomName,
			Clients: make(map[*Client]bool),
		}
		h.rooms[roomName] = room
	}
	h.mu.Unlock()

	// Handle chat messages
	for {
		var msg Message
		if err := conn.ReadJSON(&msg); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Add sender information
		msg.Sender = identity

		// Broadcast chat message to room
		h.broadcastToRoom(room, msg, nil)
	}
}

func (client *Client) readPump(h *WebSocketHandler) {
	defer func() {
		client.conn.Close()
	}()

	for {
		var msg Message
		if err := client.conn.ReadJSON(&msg); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Handle different message types
		switch msg.Type {
		case "chat":
			msg.Sender = client.identity
			h.broadcastToRoom(client.room, msg, nil)
		case "participant_update":
			h.broadcastToRoom(client.room, msg, client)
		default:
			log.Printf("Unknown message type: %s", msg.Type)
		}
	}
}

func (client *Client) writePump() {
	defer func() {
		client.conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.send:
			if !ok {
				client.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			client.conn.WriteMessage(websocket.TextMessage, message)
		}
	}
}

func (h *WebSocketHandler) broadcastToRoom(room *Room, msg Message, exclude *Client) {
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("Failed to marshal message: %v", err)
		return
	}

	room.mu.RLock()
	defer room.mu.RUnlock()

	for client := range room.Clients {
		if client != exclude {
			select {
			case client.send <- data:
			default:
				// Client's send channel is full, close it
				close(client.send)
				delete(room.Clients, client)
			}
		}
	}
}
