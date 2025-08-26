package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"

	"livekit-poc/config"
	"livekit-poc/handlers"
	"livekit-poc/services"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Load and validate configuration
	cfg := config.DefaultConfig()
	cfg.LoadFromEnv()

	if err := cfg.Validate(); err != nil {
		log.Fatal("Configuration error:", err)
	}

	// Initialize services
	livekitService := services.NewLiveKitService(cfg.LiveKit.APIKey, cfg.LiveKit.APISecret, cfg.LiveKit.URL)

	// Initialize handlers
	roomHandler := handlers.NewRoomHandler(livekitService)
	wsHandler := handlers.NewWebSocketHandler()
	transcriptWSHandler := handlers.NewTranscriptWSHandler()

	// Setup routes
	mux := http.NewServeMux()

	// Page routes
	mux.HandleFunc("/", roomHandler.HandleHome)
	mux.HandleFunc("/room/prejoin", handlers.HTTPMethodMiddleware("POST")(roomHandler.HandlePreJoin))
	mux.HandleFunc("/room/join", handlers.HTTPMethodMiddleware("POST")(roomHandler.HandleJoinRoom))
	mux.HandleFunc("/room/instant", handlers.HTTPMethodMiddleware("POST")(roomHandler.HandleInstantRoom))
	mux.HandleFunc("/room/leave", handlers.HTTPMethodMiddleware("POST")(roomHandler.HandleLeaveRoom))
	mux.HandleFunc("/pt/assessment", handlers.HTTPMethodMiddleware("POST")(roomHandler.HandlePTAssessment))

	// API routes
	mux.HandleFunc("/api/token", handlers.HTTPMethodMiddleware("POST")(roomHandler.HandleToken))
	mux.HandleFunc("/devices/video", handlers.HandleVideoDevices)
	mux.HandleFunc("/devices/audio", handlers.HandleAudioDevices)

	// Proxy LiveKit WebSocket and HTTP endpoints
	mux.HandleFunc("/rtc/", handlers.NewLiveKitWSProxyHandler(cfg.LiveKit.URL))

	// WebSocket routes
	mux.HandleFunc("/ws/room", wsHandler.HandleRoomWS)
	mux.HandleFunc("/ws/chat", wsHandler.HandleChatWS)

	// Transcript WebSocket routes
	mux.HandleFunc("/ws/transcript/", transcriptWSHandler.HandleTranscriptWS)
	mux.HandleFunc("/api/transcript/", transcriptWSHandler.HandleLiveKitDataProxy)

	// Static files
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Check if cert files exist
	if _, err := os.Stat(cfg.Security.CertFile); os.IsNotExist(err) {
		// Generate self-signed certificate
		log.Println("Certificate not found, generating self-signed certificate...")
		if err := generateSelfSignedCert(); err != nil {
			log.Fatal("Failed to generate certificate:", err)
		}
	}

	// Start HTTPS server
	log.Printf("HTTPS Server starting on https://localhost:%s", cfg.Server.HTTPSPort)
	log.Printf("Also accessible at https://magneto.local:%s", cfg.Server.HTTPSPort)
	log.Printf("LiveKit server: %s", cfg.LiveKit.URL)

	// Start HTTP redirect server
	go func() {
		redirectMux := http.NewServeMux()
		redirectMux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			target := "https://" + r.Host + r.URL.Path
			if r.Host == "localhost:"+cfg.Server.Port || r.Host == "magneto.local:"+cfg.Server.Port {
				target = "https://" + r.Host[:len(r.Host)-4] + cfg.Server.HTTPSPort + r.URL.Path
			}
			http.Redirect(w, r, target, http.StatusMovedPermanently)
		})
		log.Printf("HTTP redirect server on :%s", cfg.Server.Port)
		http.ListenAndServe(":"+cfg.Server.Port, redirectMux)
	}()

	// Configure TLS
	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}

	server := &http.Server{
		Addr:      ":" + cfg.Server.HTTPSPort,
		Handler:   mux,
		TLSConfig: tlsConfig,
	}

	if err := server.ListenAndServeTLS(cfg.Security.CertFile, cfg.Security.KeyFile); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

func generateSelfSignedCert() error {
	// Use openssl to generate certificate
	cmd := `openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
		-keyout server.key \
		-out server.crt \
		-subj "/C=US/ST=State/L=City/O=Organization/CN=localhost" \
		-addext "subjectAltName=DNS:localhost,DNS:magneto.local,IP:192.168.50.209,IP:127.0.0.1"`

	// Create the script file
	if err := os.WriteFile("generate_cert.sh", []byte("#!/bin/bash\n"+cmd), 0755); err != nil {
		return err
	}

	// Execute the script to generate the certificate
	if err := exec.Command("bash", "generate_cert.sh").Run(); err != nil {
		return fmt.Errorf("failed to generate certificate: %v", err)
	}

	return nil
}
