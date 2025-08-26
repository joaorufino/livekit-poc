package handlers

import (
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// Allow all origins for development
		return true
	},
}

// NewLiveKitWSProxyHandler creates a WebSocket proxy for LiveKit
func NewLiveKitWSProxyHandler(livekitURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Proxy request: %s %s, Upgrade: %s", r.Method, r.URL.Path, r.Header.Get("Upgrade"))

		// Remove the /rtc prefix we use for routing
		path := strings.TrimPrefix(r.URL.Path, "/rtc")

		// LiveKit expects WebSocket connections at the root path with token
		// Don't add /rtc to the target URL - LiveKit handles routing internally
		targetURL := livekitURL + path
		if r.URL.RawQuery != "" {
			targetURL += "?" + r.URL.RawQuery
		}

		log.Printf("Original path: %s, Cleaned path: %s, Final target: %s", r.URL.Path, path, targetURL)
		log.Printf("Upgrade header: %s", r.Header.Get("Upgrade"))

		// For WebSocket connections, connect to LiveKit's WebSocket endpoint
		if strings.Contains(strings.ToLower(r.Header.Get("Upgrade")), "websocket") {
			log.Printf("Proxying WebSocket to: %s", targetURL)
			proxyWebSocket(w, r, targetURL)
			return
		}

		// For regular HTTP requests, use the HTTP proxy
		log.Printf("Proxying HTTP to: %s", targetURL)
		NewLiveKitProxyHandler(livekitURL)(w, r)
	}
}

func proxyWebSocket(w http.ResponseWriter, r *http.Request, targetURL string) {
	// Parse and modify the target URL for WebSocket
	u, err := url.Parse(targetURL)
	if err != nil {
		log.Printf("Failed to parse target URL: %v", err)
		http.Error(w, "Invalid target URL", http.StatusInternalServerError)
		return
	}

	// For local development, use ws:// scheme for LiveKit
	// In production, you might want to use wss://
	if u.Scheme == "wss" || u.Scheme == "https" {
		u.Scheme = "ws"
	}
	if u.Scheme == "http" {
		u.Scheme = "ws"
	}

	log.Printf("Proxying WebSocket request to LiveKit: %s", u.String())
	log.Printf("Original request headers: %v", r.Header)
	log.Printf("Target URL scheme: %s, host: %s, path: %s", u.Scheme, u.Host, u.Path)

	// Connect to the LiveKit server first
	dialer := websocket.DefaultDialer
	targetHeaders := http.Header{}

	// Copy relevant headers
	for key, values := range r.Header {
		if !strings.HasPrefix(key, "Sec-Websocket") &&
			key != "Upgrade" && key != "Connection" && key != "Host" {
			targetHeaders[key] = values
		}
	}

	log.Printf("Attempting to connect to LiveKit WebSocket with headers: %v", targetHeaders)

	serverConn, resp, err := dialer.Dial(u.String(), targetHeaders)
	if err != nil {
		log.Printf("Failed to connect to LiveKit server at %s: %v", u.String(), err)
		if resp != nil {
			log.Printf("Response status: %d", resp.StatusCode)
			log.Printf("Response headers: %v", resp.Header)
		}
		http.Error(w, "Failed to connect to LiveKit", http.StatusBadGateway)
		return
	}
	defer serverConn.Close()

	// Now upgrade the client connection
	clientConn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade client connection: %v", err)
		return
	}
	defer clientConn.Close()

	log.Printf("WebSocket upgrade successful, starting message proxy")

	// Proxy messages between client and server
	errChan := make(chan error, 2)

	// Client to server
	go func() {
		for {
			messageType, data, err := clientConn.ReadMessage()
			if err != nil {
				errChan <- err
				return
			}
			if err := serverConn.WriteMessage(messageType, data); err != nil {
				errChan <- err
				return
			}
		}
	}()

	// Server to client
	go func() {
		for {
			messageType, data, err := serverConn.ReadMessage()
			if err != nil {
				errChan <- err
				return
			}
			if err := clientConn.WriteMessage(messageType, data); err != nil {
				errChan <- err
				return
			}
		}
	}()

	// Wait for error
	<-errChan
}
