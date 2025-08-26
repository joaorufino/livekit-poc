package handlers

import (
	"net/http"

	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// HandleDevices returns device options for select dropdowns
func HandleVideoDevices(w http.ResponseWriter, r *http.Request) {
	// Return option elements for video devices
	// These will be populated client-side via JavaScript
	w.Header().Set("Content-Type", "text/html")

	options := []g.Node{
		Option(Value("default"), g.Text("Default Camera")),
		// Additional devices will be populated by JavaScript
	}

	for _, opt := range options {
		_ = opt.Render(w)
	}
}

func HandleAudioDevices(w http.ResponseWriter, r *http.Request) {
	// Return option elements for audio devices
	// These will be populated client-side via JavaScript
	w.Header().Set("Content-Type", "text/html")

	options := []g.Node{
		Option(Value("default"), g.Text("Default Microphone")),
		// Additional devices will be populated by JavaScript
	}

	for _, opt := range options {
		_ = opt.Render(w)
	}
}
