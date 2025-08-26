package organisms

import (
	"livekit-poc/components/molecules"

	g "maragu.dev/gomponents"
	hx "maragu.dev/gomponents-htmx"
	. "maragu.dev/gomponents/html"
)

type RoomProps struct {
	RoomName     string
	UserName     string
	Token        string
	WSUrl        string
	Participants []Participant
	ShowChat     bool
}

func RoomView(props RoomProps) g.Node {
	return Div(
		ID("room"),
		Class("h-screen bg-gray-900 flex flex-col"),
		g.Attr("data-room", props.RoomName),
		g.Attr("data-token", props.Token),
		g.Attr("data-ws-url", props.WSUrl),

		// Room header
		RoomHeader(props.RoomName, len(props.Participants)),

		// Main content area
		Div(Class("flex-1 flex overflow-hidden"),
			// Video grid area
			Div(
				ID("video-container"),
				Class(func() string {
					if props.ShowChat {
						return "flex-1"
					}
					return "w-full"
				}()),

				VideoGrid(VideoGridProps{
					Participants: props.Participants,
					Layout:       GridLayoutAuto,
				}),
			),

			// Chat panel (toggleable)
			g.If(props.ShowChat,
				molecules.ChatPanel(props.RoomName, []molecules.ChatMessage{}),
			),
		),

		// Control bar
		molecules.ControlBar(molecules.ControlBarProps{
			VideoEnabled:  true,
			AudioEnabled:  true,
			ScreenEnabled: false,
			RoomID:        props.RoomName,
		}),

		// Hidden modal container
		Div(ID("modal")),

		// WebSocket connection for room events
		Div(
			hx.Ext("ws"),
			g.Attr("ws-connect", "/ws/room?room="+props.RoomName),
			ID("ws-connection"),
		),

		// Initialize LiveKit - use setTimeout to ensure app.js is loaded
		Script(g.Raw(`
			console.log('Room script loaded');
			
			function startLiveKit() {
				console.log('Starting LiveKit initialization process...');
				const roomElement = document.getElementById('room');
				console.log('Room element:', roomElement);
				
				if (!roomElement) {
					console.error('Room element not found!');
					return;
				}
				
				const token = roomElement.dataset.token;
				const wsUrl = roomElement.dataset.wsUrl;
				const roomName = roomElement.dataset.room;
				
				console.log('Data from room element:', {
					token: token ? 'Present (' + token.substring(0, 20) + '...)' : 'Missing',
					wsUrl: wsUrl,
					roomName: roomName
				});
				
				if (typeof initializeLiveKit === 'function') {
					console.log('Calling initializeLiveKit...');
					initializeLiveKit(token, wsUrl, roomName);
				} else {
					console.error('initializeLiveKit function not found!');
					console.log('typeof initializeLiveKit:', typeof initializeLiveKit);
					console.log('Available on window:', 'initializeLiveKit' in window);
					// Try again after a delay
					setTimeout(startLiveKit, 1000);
				}
			}
			
			// Try multiple approaches to ensure it runs
			if (document.readyState === 'loading') {
				document.addEventListener('DOMContentLoaded', startLiveKit);
			} else {
				// DOM already loaded
				setTimeout(startLiveKit, 100);
			}
		`)),
	)
}

func RoomHeader(roomName string, participantCount int) g.Node {
	return Header(
		Class("bg-gray-800 border-b border-gray-700 px-6 py-4"),

		Div(Class("flex items-center justify-between"),
			// Room info
			Div(Class("flex items-center space-x-4"),
				H1(Class("text-xl font-semibold text-white"),
					g.Text(roomName),
				),

				// Participant count
				Div(Class("flex items-center space-x-2 text-gray-400"),
					Span(Class("text-sm"), g.Text("👥")),
					Span(Class("text-sm"), g.Textf("%d participants", participantCount)),
				),

				// Recording indicator (placeholder)
				Div(
					ID("recording-indicator"),
					Class("hidden items-center space-x-2 px-3 py-1 bg-red-900 rounded-full"),
					Span(Class("w-2 h-2 bg-red-500 rounded-full animate-pulse")),
					Span(Class("text-xs text-red-300"), g.Text("Recording")),
				),
			),

			// Room actions
			Div(Class("flex items-center space-x-2"),
				// Layout switcher
				LayoutSwitcher(),

				// Chat toggle
				ChatToggle(),

				// Settings
				SettingsButton(),
			),
		),
	)
}

func LayoutSwitcher() g.Node {
	return Div(Class("relative"),
		Select(
			ID("layout-select"),
			Class("bg-gray-700 text-white text-sm rounded-lg px-3 py-2 pr-8 appearance-none cursor-pointer focus:outline-none focus:ring-2 focus:ring-blue-500"),
			g.Attr("onchange", "changeLayout(this.value)"),

			Option(Value("auto"), Selected(), g.Text("Auto Layout")),
			Option(Value("grid"), g.Text("Grid View")),
			Option(Value("focus"), g.Text("Focus View")),
			Option(Value("carousel"), g.Text("Carousel")),
		),
	)
}

func ChatToggle() g.Node {
	return Button(
		ID("chat-toggle"),
		Class("p-2 text-gray-400 hover:text-white hover:bg-gray-700 rounded-lg transition-colors"),
		g.Attr("onclick", "toggleChat()"),
		g.Attr("title", "Toggle chat"),

		Span(g.Text("💬")),
	)
}

func SettingsButton() g.Node {
	return Button(
		ID("settings-button"),
		Class("p-2 text-gray-400 hover:text-white hover:bg-gray-700 rounded-lg transition-colors"),
		hx.Get("/settings/modal"),
		hx.Target("#modal"),
		hx.Swap("innerHTML"),
		g.Attr("title", "Settings"),

		Span(g.Text("⚙️")),
	)
}
