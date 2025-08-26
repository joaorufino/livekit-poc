package organisms

import (
	"livekit-poc/components/atoms"
	"livekit-poc/components/molecules"

	g "maragu.dev/gomponents"
	hx "maragu.dev/gomponents-htmx"
	h "maragu.dev/gomponents/html"
)

// TranscriptPanelProps defines properties for the transcript panel
type TranscriptPanelProps struct {
	Messages       []molecules.TranscriptMessage
	Status         string
	StatusText     string
	ShowTimestamps bool
	IsCollapsed    bool
}

// TranscriptPanel creates the complete transcript panel organism
func TranscriptPanel(props TranscriptPanelProps) g.Node {
	panelHeight := "h-96"
	if props.IsCollapsed {
		panelHeight = "h-16"
	}

	return h.Div(
		h.Class("fixed bottom-20 right-4 w-96 bg-gray-900 bg-opacity-95 rounded-lg shadow-2xl p-4 flex flex-col "+panelHeight),
		h.ID("transcript-container"),
		h.Data("collapsed", boolToString(props.IsCollapsed)),

		// Header
		molecules.TranscriptHeader(),

		// Messages list (hidden when collapsed)
		g.If(!props.IsCollapsed,
			molecules.TranscriptList(molecules.TranscriptListProps{
				Messages:       props.Messages,
				ShowTimestamps: props.ShowTimestamps,
			}),
		),

		// Status bar
		atoms.TranscriptStatus(atoms.TranscriptStatusProps{
			Status: props.Status,
			Text:   props.StatusText,
		}),

		// Hidden form for HTMX updates
		h.Form(
			h.ID("transcript-form"),
			hx.Post("/transcript/update"),
			hx.Target("#transcript-container"),
			hx.Swap("outerHTML"),
			hx.Trigger("transcript-update from:body"),
		),
	)
}

// TranscriptPanelWithWebSocket creates a WebSocket-enabled transcript panel
func TranscriptPanelWithWebSocket(roomName string) g.Node {
	return h.Div(
		// Main transcript panel
		TranscriptPanel(TranscriptPanelProps{
			Messages:       []molecules.TranscriptMessage{},
			Status:         "ready",
			StatusText:     "Agent ready",
			ShowTimestamps: false,
			IsCollapsed:    false,
		}),

		// WebSocket connection for real-time updates
		h.Div(
			h.ID("transcript-ws"),
			hx.Ext("ws"),
			g.Attr("ws-connect", "/ws/transcript/"+roomName),
		),

		// JavaScript for handling transcript updates
		h.Script(g.Raw(`
			// Handle transcript WebSocket messages
			document.addEventListener('DOMContentLoaded', function() {
				// Initialize transcript handler
				window.transcriptHandler = new TranscriptHandler();
			});
			
			class TranscriptHandler {
				constructor() {
					this.messages = [];
					this.currentStatus = 'ready';
					this.init();
				}
				
				init() {
					// Listen for LiveKit data messages
					if (window.room) {
						window.room.on('dataReceived', this.handleDataReceived.bind(this));
					}
					
					// Listen for HTMX WebSocket messages
					document.body.addEventListener('htmx:wsAfterMessage', this.handleWSMessage.bind(this));
				}
				
				handleDataReceived(payload, participant, topic) {
					if (topic === 'transcripts' || topic === 'agent-transcripts') {
						const decoder = new TextDecoder();
						const data = JSON.parse(decoder.decode(payload));
						this.processTranscriptData(data);
					}
				}
				
				handleWSMessage(event) {
					const data = JSON.parse(event.detail.message);
					if (data.type === 'transcript') {
						this.processTranscriptData(data);
					}
				}
				
				processTranscriptData(data) {
					switch(data.type) {
						case 'user_speech':
							this.addMessage('user', data.text, data.is_final);
							break;
						case 'agent_speech':
							this.addMessage('agent', data.text, true);
							break;
						case 'agent_thinking':
							this.updateStatus('thinking', data.text);
							break;
						case 'agent_status':
							this.updateStatus(data.status, data.content);
							break;
					}
				}
				
				addMessage(speaker, text, isFinal) {
					const container = document.getElementById('transcript-messages');
					if (!container) return;
					
					const messageId = isFinal ? null : 'transcript-' + speaker + '-current';
					let messageEl = messageId ? document.getElementById(messageId) : null;
					
					if (!messageEl || isFinal) {
						// Create new message element
						messageEl = this.createMessageElement(speaker, text, isFinal);
						
						// Remove temporary message if this is final
						if (isFinal && messageId) {
							const tempEl = document.getElementById(messageId);
							if (tempEl) tempEl.remove();
						}
						
						container.appendChild(messageEl);
					} else {
						// Update existing temporary message
						const textEl = messageEl.querySelector('.text-white');
						if (textEl) textEl.textContent = text;
					}
					
					// Auto-scroll
					container.scrollTop = container.scrollHeight;
				}
				
				createMessageElement(speaker, text, isFinal) {
					const div = document.createElement('div');
					div.className = speaker === 'user' ? 
						'bg-blue-900/50 rounded-lg p-3 mb-2' : 
						'bg-gray-800/50 rounded-lg p-3 mb-2';
					
					if (!isFinal) {
						div.className += ' opacity-60';
						div.id = 'transcript-' + speaker + '-current';
					}
					
					div.innerHTML = `+"`"+`
						<div class="flex items-start space-x-2">
							<div class="flex-shrink-0">
								<div class="w-8 h-8 ${speaker === 'user' ? 'bg-blue-600' : 'bg-green-600'} rounded-full flex items-center justify-center text-sm">
									${speaker === 'user' ? '👤' : '🤖'}
								</div>
							</div>
							<div class="flex-1">
								<div class="text-xs text-gray-500 mb-1">
									${speaker === 'user' ? 'You' : 'AI Assistant'}
								</div>
								<div class="text-sm text-white">${text}</div>
							</div>
						</div>
					`+"`"+`;
					
					return div;
				}
				
				updateStatus(status, text) {
					const statusEl = document.getElementById('status-text');
					const indicatorEl = statusEl?.previousElementSibling;
					
					if (statusEl) {
						statusEl.textContent = text || this.getStatusText(status);
					}
					
					if (indicatorEl) {
						indicatorEl.className = this.getStatusClass(status);
					}
					
					this.currentStatus = status;
				}
				
				getStatusText(status) {
					const texts = {
						'ready': 'Agent ready',
						'listening': 'Listening...',
						'thinking': 'Processing...',
						'speaking': 'Agent is speaking'
					};
					return texts[status] || 'Agent ready';
				}
				
				getStatusClass(status) {
					const classes = {
						'ready': 'w-2 h-2 bg-gray-500 rounded-full mr-2',
						'listening': 'w-2 h-2 bg-blue-500 rounded-full mr-2 animate-pulse',
						'thinking': 'w-2 h-2 bg-yellow-500 rounded-full mr-2 animate-pulse',
						'speaking': 'w-2 h-2 bg-green-500 rounded-full mr-2 animate-pulse'
					};
					return classes[status] || classes['ready'];
				}
			}
			
			// Export transcript function
			function exportTranscript() {
				const messages = document.querySelectorAll('#transcript-messages > div');
				let transcript = 'Transcript Export\n' + '='.repeat(50) + '\n\n';
				
				messages.forEach(msg => {
					const speaker = msg.querySelector('.text-gray-500')?.textContent || 'Unknown';
					const text = msg.querySelector('.text-white')?.textContent || '';
					transcript += speaker + ': ' + text + '\n\n';
				});
				
				// Create download
				const blob = new Blob([transcript], { type: 'text/plain' });
				const url = URL.createObjectURL(blob);
				const a = document.createElement('a');
				a.href = url;
				a.download = 'transcript-' + new Date().toISOString() + '.txt';
				a.click();
				URL.revokeObjectURL(url);
			}
			
			// Toggle transcript panel
			function toggleTranscript() {
				const container = document.getElementById('transcript-container');
				const messages = document.getElementById('transcript-messages');
				const toggleBtn = document.getElementById('toggle-transcript');
				
				if (container.dataset.collapsed === 'true') {
					// Expand
					container.classList.remove('h-16');
					container.classList.add('h-96');
					container.dataset.collapsed = 'false';
					if (messages) messages.style.display = 'block';
					
					// Update icon
					toggleBtn.innerHTML = '<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"></path></svg>';
				} else {
					// Collapse
					container.classList.remove('h-96');
					container.classList.add('h-16');
					container.dataset.collapsed = 'true';
					if (messages) messages.style.display = 'none';
					
					// Update icon
					toggleBtn.innerHTML = '<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 15l7-7 7 7"></path></svg>';
				}
			}
		`)),
	)
}

func boolToString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
