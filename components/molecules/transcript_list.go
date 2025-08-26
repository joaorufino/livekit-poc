package molecules

import (
	"livekit-poc/components/atoms"

	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

// TranscriptMessage represents a single transcript entry
type TranscriptMessage struct {
	ID         string
	Speaker    string
	Text       string
	Timestamp  string
	IsFinal    bool
	IsThinking bool
}

// TranscriptListProps defines properties for transcript list
type TranscriptListProps struct {
	Messages       []TranscriptMessage
	ShowTimestamps bool
}

// TranscriptList creates a scrollable list of transcript messages
func TranscriptList(props TranscriptListProps) g.Node {
	return h.Div(
		h.Class("flex-1 overflow-y-auto space-y-2 mb-3"),
		h.ID("transcript-messages"),
		h.DataAttr("show-timestamps", boolToString(props.ShowTimestamps)),

		// Render all messages
		g.Group(renderMessages(props.Messages, props.ShowTimestamps)),
	)
}

// TranscriptHeader creates the header for the transcript panel
func TranscriptHeader() g.Node {
	return h.Div(
		h.Class("flex items-center justify-between mb-3 border-b border-gray-700 pb-2"),

		// Title with live indicator
		h.H3(
			h.Class("text-white font-semibold flex items-center"),
			h.Span(
				h.Class("w-2 h-2 bg-green-500 rounded-full mr-2 animate-pulse"),
			),
			g.Text("Live Transcript"),
		),

		// Controls
		h.Div(
			h.Class("flex items-center space-x-2"),

			// Export button
			h.Button(
				h.ID("export-transcript"),
				h.Class("text-gray-400 hover:text-white p-1"),
				h.Title("Export transcript"),
				g.Attr("onclick", "exportTranscript()"),
				exportIcon(),
			),

			// Toggle button
			h.Button(
				h.ID("toggle-transcript"),
				h.Class("text-gray-400 hover:text-white p-1"),
				h.Title("Toggle transcript"),
				g.Attr("onclick", "toggleTranscript()"),
				chevronDownIcon(),
			),
		),
	)
}

func renderMessages(messages []TranscriptMessage, showTimestamps bool) []g.Node {
	var nodes []g.Node

	for _, msg := range messages {
		timestamp := ""
		if showTimestamps {
			timestamp = msg.Timestamp
		}

		msgNode := h.Div(
			g.If(msg.ID != "", h.ID(msg.ID)),
			atoms.TranscriptBubble(atoms.TranscriptBubbleProps{
				Speaker:    msg.Speaker,
				Text:       msg.Text,
				Timestamp:  timestamp,
				IsFinal:    msg.IsFinal,
				IsThinking: msg.IsThinking,
			}),
		)
		nodes = append(nodes, msgNode)
	}

	return nodes
}

func boolToString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func exportIcon() g.Node {
	return g.Raw(`<svg class="w-5 h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
		<path d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" stroke-linecap="round" stroke-linejoin="round"/>
	</svg>`)
}

func chevronDownIcon() g.Node {
	return g.Raw(`<svg class="w-5 h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
		<path d="M19 9l-7 7-7-7" stroke-linecap="round" stroke-linejoin="round"/>
	</svg>`)
}
