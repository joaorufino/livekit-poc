package atoms

import (
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

// TranscriptStatusProps defines properties for transcript status indicator
type TranscriptStatusProps struct {
	Status string // "ready", "listening", "thinking", "speaking"
	Text   string
}

// TranscriptStatus creates a status indicator for the transcript panel
func TranscriptStatus(props TranscriptStatusProps) g.Node {
	statusColors := map[string]string{
		"ready":     "bg-gray-500",
		"listening": "bg-blue-500 animate-pulse",
		"thinking":  "bg-yellow-500 animate-pulse",
		"speaking":  "bg-green-500 animate-pulse",
	}

	statusText := props.Text
	if statusText == "" {
		statusText = getDefaultStatusText(props.Status)
	}

	return h.Div(
		h.Class("border-t border-gray-700 pt-2"),
		h.ID("transcript-status"),
		h.DataAttr("status", props.Status),

		h.Div(
			h.Class("flex items-center text-sm text-gray-400"),

			// Status indicator dot
			h.Span(
				h.Class("w-2 h-2 rounded-full mr-2 "+statusColors[props.Status]),
			),

			// Status text
			h.Span(
				h.ID("status-text"),
				g.Text(statusText),
			),
		),
	)
}

func getDefaultStatusText(status string) string {
	texts := map[string]string{
		"ready":     "Agent ready",
		"listening": "Listening...",
		"thinking":  "Processing...",
		"speaking":  "Agent is speaking",
	}

	if text, ok := texts[status]; ok {
		return text
	}
	return "Agent ready"
}
