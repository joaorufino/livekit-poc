package molecules

import (
	"livekit-poc/components/atoms"

	g "maragu.dev/gomponents"
	hx "maragu.dev/gomponents-htmx"
	. "maragu.dev/gomponents/html"
)

type ChatMessage struct {
	ID        string
	Sender    string
	Message   string
	Timestamp string
	IsOwn     bool
}

func ChatPanel(roomID string, messages []ChatMessage) g.Node {
	return Div(
		ID("chat-panel"),
		Class("w-80 h-full bg-gray-900 border-l border-gray-800 flex flex-col"),

		// Header
		Div(Class("p-4 border-b border-gray-800"),
			H3(Class("text-lg font-semibold text-white flex items-center"),
				atoms.Icon(atoms.IconChat, "mr-2"),
				g.Text("Chat"),
			),
		),

		// Messages area
		Div(
			ID("chat-messages"),
			Class("flex-1 overflow-y-auto p-4 space-y-3"),
			hx.Ext("ws"),
			g.Attr("ws-connect", "/ws/chat?room="+roomID),

			g.Map(messages, func(msg ChatMessage) g.Node {
				return ChatMessageComponent(msg)
			}),
		),

		// Input area
		Form(
			ID("chat-form"),
			Class("p-4 border-t border-gray-800"),
			g.Attr("ws-send", ""),
			hx.Trigger("submit"),
			hx.Vals(`{"type": "chat"}`),

			Div(Class("flex space-x-2"),
				atoms.TextInput(atoms.InputProps{
					ID:          "chat-input",
					Name:        "message",
					Placeholder: "Type a message...",
					Class:       "flex-1",
					Attrs: []g.Node{
						g.Attr("autocomplete", "off"),
					},
				}),

				atoms.ButtonComponent(atoms.ButtonProps{
					Text:    "Send",
					Variant: atoms.ButtonPrimary,
					Attrs: []g.Node{
						Type("submit"),
					},
				}),
			),
		),
	)
}

func ChatMessageComponent(msg ChatMessage) g.Node {
	alignClass := "flex flex-col"
	messageClass := "max-w-[70%] rounded-lg p-3"

	if msg.IsOwn {
		alignClass += " items-end"
		messageClass += " bg-blue-600 text-white"
	} else {
		alignClass += " items-start"
		messageClass += " bg-gray-800 text-gray-100"
	}

	return Div(
		ID("msg-"+msg.ID),
		Class(alignClass),

		// Sender name (if not own message)
		g.If(!msg.IsOwn,
			Span(Class("text-xs text-gray-400 mb-1"), g.Text(msg.Sender)),
		),

		// Message bubble
		Div(Class(messageClass),
			P(Class("text-sm"), g.Text(msg.Message)),
		),

		// Timestamp
		Span(Class("text-xs text-gray-500 mt-1"), g.Text(msg.Timestamp)),
	)
}
