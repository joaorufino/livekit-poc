package templates

import (
	"livekit-poc/components/molecules"
	"livekit-poc/components/organisms"

	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type MeetingTemplateProps struct {
	RoomName         string
	Participants     []organisms.Participant
	LocalParticipant *organisms.Participant
	ShowSidebar      bool
	SidebarContent   g.Node
	VideoGridLayout  organisms.VideoGridLayout
	ShowChat         bool
	ChatMessages     []molecules.ChatMessage
	ConnectionStatus string
}

func MeetingTemplate(props MeetingTemplateProps) g.Node {
	return Div(
		Class("h-screen bg-gray-900 flex flex-col"),

		// Header
		MeetingHeader(props.RoomName, len(props.Participants), props.ConnectionStatus),

		// Main content area
		Div(
			Class("flex-1 flex overflow-hidden"),

			// Video grid container
			Div(
				Class(func() string {
					if props.ShowSidebar {
						return "flex-1"
					}
					return "w-full"
				}()),

				organisms.VideoGrid(organisms.VideoGridProps{
					Participants:     props.Participants,
					Layout:           props.VideoGridLayout,
					LocalParticipant: props.LocalParticipant,
				}),
			),

			// Sidebar
			g.If(props.ShowSidebar,
				props.SidebarContent,
			),
		),

		// Control bar
		MeetingControlBar(),
	)
}

func MeetingHeader(roomName string, participantCount int, status string) g.Node {
	return Header(
		Class("bg-gray-900 border-b border-gray-800 px-6 py-4"),
		Div(
			Class("flex items-center justify-between"),

			// Left section
			Div(
				Class("flex items-center space-x-4"),
				H1(
					Class("text-xl font-semibold text-white"),
					g.Text(roomName),
				),
				ConnectionStatusBadge(status),
			),

			// Center section
			Div(
				Class("flex items-center space-x-2"),
				RecordingIndicator(false),
			),

			// Right section
			Div(
				Class("flex items-center space-x-4"),
				ParticipantCounter(participantCount),
				MeetingTimer(),
			),
		),
	)
}

func ConnectionStatusBadge(status string) g.Node {
	var color, text string
	switch status {
	case "connected":
		color = "bg-green-500"
		text = "Connected"
	case "connecting":
		color = "bg-yellow-500"
		text = "Connecting..."
	case "disconnected":
		color = "bg-red-500"
		text = "Disconnected"
	default:
		color = "bg-gray-500"
		text = "Unknown"
	}

	return Div(
		Class("flex items-center space-x-2 px-3 py-1 rounded-full bg-gray-800"),
		Span(Class("w-2 h-2 rounded-full "+color)),
		Span(Class("text-xs text-gray-400"), g.Text(text)),
	)
}

func RecordingIndicator(isRecording bool) g.Node {
	if !isRecording {
		return nil
	}

	return Div(
		Class("flex items-center space-x-2 px-3 py-1 rounded-full bg-red-500/20 border border-red-500/50"),
		Span(Class("w-2 h-2 rounded-full bg-red-500 animate-pulse")),
		Span(Class("text-xs text-red-400"), g.Text("Recording")),
	)
}

func ParticipantCounter(count int) g.Node {
	return Div(
		Class("flex items-center space-x-2 text-gray-400"),
		SVG(
			Class("w-5 h-5"),
			g.Attr("fill", "currentColor"),
			g.Attr("viewBox", "0 0 24 24"),
			g.Raw(`<path d="M16 11c1.66 0 2.99-1.34 2.99-3S17.66 5 16 5c-1.66 0-3 1.34-3 3s1.34 3 3 3zm-8 0c1.66 0 2.99-1.34 2.99-3S9.66 5 8 5C6.34 5 5 6.34 5 8s1.34 3 3 3zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5c0-2.33-4.67-3.5-7-3.5zm8 0c-.29 0-.62.02-.97.05 1.16.84 1.97 1.97 1.97 3.45V19h6v-2.5c0-2.33-4.67-3.5-7-3.5z"/>`),
		),
		Span(
			Class("text-sm participant-count"),
			g.Textf("%d participant%s", count, func() string {
				if count != 1 {
					return "s"
				}
				return ""
			}()),
		),
	)
}

func MeetingTimer() g.Node {
	return Div(
		ID("meeting-timer"),
		Class("text-sm text-gray-400"),
		g.Text("00:00"),
	)
}

func MeetingControlBar() g.Node {
	return Div(
		Class("bg-gray-900 border-t border-gray-800 px-6 py-4"),
		Div(
			Class("flex items-center justify-center space-x-2"),

			// Media controls
			molecules.MediaControl(molecules.MediaControlProps{
				Type:        "audio",
				IsEnabled:   true,
				OnClick:     "toggleAudio()",
				ShowTooltip: true,
				ID:          "toggle-audio",
			}),

			molecules.MediaControl(molecules.MediaControlProps{
				Type:        "video",
				IsEnabled:   true,
				OnClick:     "toggleVideo()",
				ShowTooltip: true,
				ID:          "toggle-video",
			}),

			molecules.MediaControl(molecules.MediaControlProps{
				Type:        "screen",
				IsEnabled:   false,
				OnClick:     "toggleScreen()",
				ShowTooltip: true,
				ID:          "toggle-screen",
			}),

			// Separator
			Div(Class("w-px h-8 bg-gray-700 mx-2")),

			// Secondary controls
			MoreOptionsButton(),

			// Leave button
			LeaveButton(),
		),
	)
}

func MoreOptionsButton() g.Node {
	return Button(
		Class("p-3 rounded-full bg-gray-800 hover:bg-gray-700 text-gray-300 transition-colors"),
		g.Attr("onclick", "toggleOptions()"),
		SVG(
			Class("w-5 h-5"),
			g.Attr("fill", "currentColor"),
			g.Attr("viewBox", "0 0 24 24"),
			g.Raw(`<path d="M12 8c1.1 0 2-.9 2-2s-.9-2-2-2-2 .9-2 2 .9 2 2 2zm0 2c-1.1 0-2 .9-2 2s.9 2 2 2 2-.9 2-2-.9-2-2-2zm0 6c-1.1 0-2 .9-2 2s.9 2 2 2 2-.9 2-2-.9-2-2-2z"/>`),
		),
	)
}

func LeaveButton() g.Node {
	return Button(
		ID("leave-room"),
		Class("px-6 py-3 rounded-full bg-red-600 hover:bg-red-700 text-white font-medium transition-colors"),
		g.Attr("onclick", "leaveRoom()"),
		g.Text("Leave"),
	)
}
