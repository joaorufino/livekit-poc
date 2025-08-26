package pages

import (
	"livekit-poc/components/molecules"
	"livekit-poc/components/organisms"
	"livekit-poc/templates"

	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// PTAssessmentPage creates a simple agent communication test interface
func PTAssessmentPage(props RoomPageProps) g.Node {
	// Create sidebar with chat for agent messages
	sidebarContent := organisms.Sidebar(organisms.SidebarProps{
		IsOpen:       true,
		Participants: []molecules.ParticipantInfoProps{},
		ShowChat:     true,
		ChatMessages: []molecules.ChatMessage{},
		CurrentUser:  props.UserName,
		RoomName:     props.RoomName,
	})

	return templates.BaseTemplate(templates.BaseTemplateProps{
		Title:       "Agent Communication Test",
		Description: "Test LiveKit Agent Communication",
		Body: []g.Node{
			// Use the meeting template with video grid and controls
			templates.MeetingTemplate(templates.MeetingTemplateProps{
				RoomName:         props.RoomName,
				Participants:     []organisms.Participant{},
				LocalParticipant: nil,
				ShowSidebar:      true,
				SidebarContent:   sidebarContent,
				VideoGridLayout:  organisms.GridLayoutAuto,
				ShowChat:         true,
				ChatMessages:     []molecules.ChatMessage{},
				ConnectionStatus: "connecting",
			}),

			// Hidden data for initialization
			Div(
				ID("room-data"),
				Class("hidden"),
				g.Attr("data-room", props.RoomName),
				g.Attr("data-token", props.Token),
				g.Attr("data-ws-url", props.WSUrl),
				g.Attr("data-username", props.UserName),
			),

			// Initialize LiveKit with media enabled for agent interaction
			Script(g.Raw(`
				async function startAgentRoom() {
					console.log('Starting agent room initialization...');
					const roomElement = document.getElementById('room-data');
					
					if (!roomElement) {
						console.error('Room element not found!');
						return;
					}
					
					const token = roomElement.dataset.token;
					const wsUrl = roomElement.dataset.wsUrl;
					const roomName = roomElement.dataset.room;
					
					if (typeof initializeLiveKit === 'function') {
						console.log('Initializing LiveKit connection...');
						// Initialize room - app.js will handle the connection
						await initializeLiveKit(token, wsUrl, roomName);
						
						// Wait a bit for room to be ready, then enable media
						setTimeout(async () => {
							if (window.room && window.room.localParticipant) {
								try {
									// Enable microphone for voice interaction with agent
									await window.room.localParticipant.setMicrophoneEnabled(true);
									console.log('Microphone enabled for agent interaction');
									
									// Enable camera 
									await window.room.localParticipant.setCameraEnabled(true);
									console.log('Camera enabled');
								} catch (error) {
									console.error('Error enabling media:', error);
									alert('Please allow camera and microphone access to interact with the agent');
								}
							}
						}, 2000);
					} else {
						console.error('initializeLiveKit function not found, retrying...');
						setTimeout(startAgentRoom, 1000);
					}
				}
				
				// Start when page loads
				if (document.readyState === 'loading') {
					document.addEventListener('DOMContentLoaded', startAgentRoom);
				} else {
					setTimeout(startAgentRoom, 100);
				}
			`)),
		},
	})
}
