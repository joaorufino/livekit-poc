package organisms

import (
	"fmt"
	"livekit-poc/components/atoms"
	"livekit-poc/components/molecules"

	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type SidebarProps struct {
	IsOpen       bool
	Participants []molecules.ParticipantInfoProps
	ShowChat     bool
	ChatMessages []molecules.ChatMessage
	CurrentUser  string
	RoomName     string
}

func Sidebar(props SidebarProps) g.Node {
	if !props.IsOpen {
		return nil
	}

	return Aside(
		Class("w-80 bg-gray-900 border-l border-gray-800 flex flex-col h-full"),

		// Tabs
		Div(
			Class("flex border-b border-gray-800"),
			TabButton("participants", "Participants", true),
			TabButton("chat", "Chat", false),
		),

		// Content
		Div(
			Class("flex-1 overflow-hidden"),

			// Participants panel
			Div(
				ID("participants-panel"),
				Class("h-full overflow-y-auto p-4 space-y-2"),
				g.Attr("data-panel", "participants"),

				// Participant count
				Div(
					Class("flex items-center justify-between mb-4"),
					H3(
						Class("text-sm font-semibold text-gray-400 uppercase tracking-wider"),
						g.Text("In Meeting"),
					),
					atoms.Badge(atoms.BadgeProps{
						Text:    fmt.Sprintf("%d", len(props.Participants)),
						Variant: atoms.BadgeSecondary,
					}),
				),

				// Participant list
				g.Map(props.Participants, func(p molecules.ParticipantInfoProps) g.Node {
					return molecules.ParticipantInfo(p)
				}),
			),

			// Chat panel
			g.If(props.ShowChat,
				molecules.ChatPanel(props.RoomName, props.ChatMessages),
			),
		),
	)
}

func TabButton(id, text string, isActive bool) g.Node {
	activeClass := ""
	if isActive {
		activeClass = "border-b-2 border-blue-500 text-white"
	} else {
		activeClass = "text-gray-400 hover:text-white"
	}

	return Button(
		ID("tab-"+id),
		Class("flex-1 px-4 py-3 text-sm font-medium transition-colors "+activeClass),
		g.Attr("data-tab", id),
		g.Attr("onclick", "switchTab('"+id+"')"),
		g.Text(text),
	)
}
