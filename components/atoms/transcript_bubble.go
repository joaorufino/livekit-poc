package atoms

import (
	"fmt"
	"strings"

	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

// TranscriptBubbleProps defines properties for a transcript bubble
type TranscriptBubbleProps struct {
	Speaker    string // "user" or "agent"
	Text       string
	Timestamp  string
	IsFinal    bool
	IsThinking bool
}

// TranscriptBubble creates a single transcript message bubble
func TranscriptBubble(props TranscriptBubbleProps) g.Node {
	speakerStyles := map[string]string{
		"user":  "bg-blue-900/50",
		"agent": "bg-gray-800/50",
	}

	avatarStyles := map[string]string{
		"user":  "bg-blue-600",
		"agent": "bg-green-600",
	}

	avatarEmoji := map[string]string{
		"user":  "👤",
		"agent": "🤖",
	}

	bubbleStyle := speakerStyles[props.Speaker]
	avatarStyle := avatarStyles[props.Speaker]
	emoji := avatarEmoji[props.Speaker]

	// Add opacity for non-final transcripts
	if !props.IsFinal {
		bubbleStyle += " opacity-60"
	}

	return h.Div(
		h.Class("rounded-lg p-3 mb-2 "+bubbleStyle),
		h.DataAttr("transcript-bubble", props.Speaker),
		h.DataAttr("final", fmt.Sprintf("%t", props.IsFinal)),

		h.Div(
			h.Class("flex items-start space-x-2"),

			// Avatar
			h.Div(
				h.Class("flex-shrink-0"),
				h.Div(
					h.Class("w-8 h-8 rounded-full flex items-center justify-center text-sm "+avatarStyle),
					g.Text(emoji),
				),
			),

			// Content
			h.Div(
				h.Class("flex-1"),

				// Speaker label
				h.Div(
					h.Class("text-xs text-gray-500 mb-1"),
					g.Text(getSpeakerLabel(props.Speaker)),
				),

				// Message text
				h.Div(
					h.Class("text-sm text-white"),
					g.If(props.IsThinking,
						h.Div(
							h.Class("flex items-center space-x-2"),
							ThinkingIndicator(),
							h.Span(
								h.Class("italic text-gray-400"),
								g.Text(props.Text),
							),
						),
					),
					g.If(!props.IsThinking,
						g.Text(props.Text),
					),
				),

				// Timestamp
				g.If(props.Timestamp != "",
					h.Div(
						h.Class("text-xs text-gray-600 mt-1"),
						g.Text(props.Timestamp),
					),
				),
			),
		),
	)
}

// ThinkingIndicator creates animated dots for thinking state
func ThinkingIndicator() g.Node {
	return h.Div(
		h.Class("flex space-x-1"),
		h.Div(
			h.Class("w-1 h-1 bg-gray-400 rounded-full animate-bounce"),
			h.Style("animation-delay: 0ms"),
		),
		h.Div(
			h.Class("w-1 h-1 bg-gray-400 rounded-full animate-bounce"),
			h.Style("animation-delay: 150ms"),
		),
		h.Div(
			h.Class("w-1 h-1 bg-gray-400 rounded-full animate-bounce"),
			h.Style("animation-delay: 300ms"),
		),
	)
}

func getSpeakerLabel(speaker string) string {
	labels := map[string]string{
		"user":  "You",
		"agent": "AI Assistant",
	}

	if label, ok := labels[speaker]; ok {
		return label
	}
	return strings.Title(speaker)
}
