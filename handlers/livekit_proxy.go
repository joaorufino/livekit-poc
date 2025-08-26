package handlers

import (
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
)

// NewLiveKitProxyHandler creates a handler that proxies requests to the LiveKit server
func NewLiveKitProxyHandler(livekitURL string) http.HandlerFunc {
	// Convert ws:// to http://
	targetURL := strings.Replace(livekitURL, "ws://", "http://", 1)
	targetURL = strings.Replace(targetURL, "wss://", "https://", 1)

	parsedURL, _ := url.Parse(targetURL)

	return func(w http.ResponseWriter, r *http.Request) {
		// Enable CORS headers for the proxy
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Create the proxied URL - remove /rtc prefix we use for routing
		path := strings.TrimPrefix(r.URL.Path, "/rtc")

		proxyURL := parsedURL.Scheme + "://" + parsedURL.Host + path
		if r.URL.RawQuery != "" {
			proxyURL += "?" + r.URL.RawQuery
		}

		log.Printf("HTTP Proxy: %s %s -> %s", r.Method, r.URL.Path, proxyURL)

		// Create a new request to the LiveKit server
		proxyReq, err := http.NewRequest(r.Method, proxyURL, r.Body)
		if err != nil {
			http.Error(w, "Failed to create proxy request", http.StatusInternalServerError)
			return
		}

		// Copy headers from the original request
		for key, values := range r.Header {
			for _, value := range values {
				proxyReq.Header.Add(key, value)
			}
		}

		// Make the request to LiveKit server
		client := &http.Client{}
		resp, err := client.Do(proxyReq)
		if err != nil {
			http.Error(w, "Failed to proxy request", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		// Copy response headers (but preserve our CORS headers)
		for key, values := range resp.Header {
			// Skip headers that might conflict with CORS
			if key == "Access-Control-Allow-Origin" ||
				key == "Access-Control-Allow-Methods" ||
				key == "Access-Control-Allow-Headers" {
				continue
			}
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}

		// Ensure CORS headers are set after copying response headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		// Set the status code
		w.WriteHeader(resp.StatusCode)

		// Copy the response body
		io.Copy(w, resp.Body)
	}
}
