package pages

import (
	"livekit-poc/components/molecules"
	"livekit-poc/components/organisms"
	"livekit-poc/templates"

	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type RoomPageProps struct {
	RoomName string
	UserName string
	Token    string
	WSUrl    string
}

func RoomPage(props RoomPageProps) g.Node {
	// Create empty sidebar for now - will be populated dynamically
	sidebarContent := organisms.Sidebar(organisms.SidebarProps{
		IsOpen:       false,
		Participants: []molecules.ParticipantInfoProps{},
		ShowChat:     true,
		ChatMessages: []molecules.ChatMessage{},
		CurrentUser:  props.UserName,
	})

	return templates.BaseTemplate(templates.BaseTemplateProps{
		Title:       "Room: " + props.RoomName + " - LiveKit Conference",
		Description: "Video conference room",
		Body: []g.Node{
			templates.MeetingTemplate(templates.MeetingTemplateProps{
				RoomName:         props.RoomName,
				Participants:     []organisms.Participant{},
				LocalParticipant: nil,
				ShowSidebar:      false,
				SidebarContent:   sidebarContent,
				VideoGridLayout:  organisms.GridLayoutAuto,
				ShowChat:         false,
				ChatMessages:     []molecules.ChatMessage{},
				ConnectionStatus: "connecting",
			}),
			// Hidden data for JavaScript initialization
			Div(
				ID("room-data"),
				Class("hidden"),
				g.Attr("data-room", props.RoomName),
				g.Attr("data-token", props.Token),
				g.Attr("data-ws-url", props.WSUrl),
				g.Attr("data-username", props.UserName),
			),
			// Initialize LiveKit connection
			Script(g.Raw(`
				function startLiveKit() {
					console.log('Starting LiveKit initialization...');
					const roomElement = document.getElementById('room-data');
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
		},
	})
}

func PreJoinPage(roomName, userName string) g.Node {
	return templates.BaseTemplate(templates.BaseTemplateProps{
		Title:       "Setup - LiveKit Conference",
		Description: "Setup your devices before joining",
		Body: []g.Node{
			organisms.PreJoin(organisms.PreJoinProps{
				RoomName: roomName,
				UserName: userName,
			}),
		},
	})
}
