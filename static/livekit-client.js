let room;
let localParticipant;

async function initializeLiveKit(token, url, roomName) {
    try {
        // Create LiveKit room instance
        room = new LiveKitClient.Room({
            adaptiveStream: true,
            dynacast: true,
            videoCaptureDefaults: {
                resolution: LiveKitClient.VideoPresets.h720.resolution,
            },
        });
        
        // Set up event handlers
        room.on(LiveKitClient.RoomEvent.TrackSubscribed, handleTrackSubscribed);
        room.on(LiveKitClient.RoomEvent.TrackUnsubscribed, handleTrackUnsubscribed);
        room.on(LiveKitClient.RoomEvent.ParticipantConnected, handleParticipantConnected);
        room.on(LiveKitClient.RoomEvent.ParticipantDisconnected, handleParticipantDisconnected);
        room.on(LiveKitClient.RoomEvent.DataReceived, handleDataReceived);
        
        // Connect to room
        await room.connect(url, token);
        console.log('Connected to room:', roomName);
        
        // Publish local tracks
        await room.localParticipant.enableCameraAndMicrophone();
        
        // Display local video
        const localVideo = document.getElementById('local-video');
        if (room.localParticipant.videoTracks.size > 0) {
            const publication = Array.from(room.localParticipant.videoTracks.values())[0];
            const track = publication.track;
            track.attach(localVideo);
        }
        
        setupControls();
        
    } catch (error) {
        console.error('Failed to connect:', error);
        alert('Failed to connect to room: ' + error.message);
    }
}

function handleTrackSubscribed(track, publication, participant) {
    console.log('Track subscribed:', track.kind, participant.identity);
    
    if (track.kind === 'video') {
        const element = track.attach();
        element.classList.add('w-full', 'h-full', 'object-cover', 'rounded-lg');
        
        const container = createParticipantContainer(participant);
        container.appendChild(element);
        
        document.getElementById('video-grid').appendChild(container);
    } else if (track.kind === 'audio') {
        const element = track.attach();
        document.body.appendChild(element);
    }
}

function handleTrackUnsubscribed(track, publication, participant) {
    track.detach();
    const container = document.getElementById(`participant-${participant.sid}`);
    if (container) {
        container.remove();
    }
}

function handleParticipantConnected(participant) {
    console.log('Participant connected:', participant.identity);
    showNotification(`${participant.identity} joined the room`);
}

function handleParticipantDisconnected(participant) {
    console.log('Participant disconnected:', participant.identity);
    showNotification(`${participant.identity} left the room`);
}

function handleDataReceived(payload, participant) {
    const decoder = new TextDecoder();
    const message = JSON.parse(decoder.decode(payload));
    console.log('Data received:', message, 'from:', participant.identity);
    
    if (message.type === 'chat') {
        displayChatMessage(participant.identity, message.text);
    }
}

function createParticipantContainer(participant) {
    const container = document.createElement('div');
    container.id = `participant-${participant.sid}`;
    container.className = 'relative aspect-video bg-gray-800 rounded-lg overflow-hidden';
    
    const nameTag = document.createElement('div');
    nameTag.className = 'absolute bottom-2 left-2 bg-black bg-opacity-50 px-2 py-1 rounded text-sm';
    nameTag.textContent = participant.identity;
    container.appendChild(nameTag);
    
    return container;
}

function setupControls() {
    // Toggle video
    document.getElementById('toggle-video').addEventListener('click', async () => {
        const enabled = room.localParticipant.isCameraEnabled;
        await room.localParticipant.setCameraEnabled(!enabled);
        document.getElementById('toggle-video').textContent = enabled ? '📹❌' : '📹';
    });
    
    // Toggle audio  
    document.getElementById('toggle-audio').addEventListener('click', async () => {
        const enabled = room.localParticipant.isMicrophoneEnabled;
        await room.localParticipant.setMicrophoneEnabled(!enabled);
        document.getElementById('toggle-audio').textContent = enabled ? '🎤❌' : '🎤';
    });
    
    // Screen share
    document.getElementById('share-screen').addEventListener('click', async () => {
        if (room.localParticipant.isScreenShareEnabled) {
            await room.localParticipant.setScreenShareEnabled(false);
        } else {
            await room.localParticipant.setScreenShareEnabled(true);
        }
    });
    
    // Leave room
    document.getElementById('leave-btn').addEventListener('click', () => {
        room.disconnect();
        window.location.href = '/';
    });
}

function showNotification(message) {
    // Create notification element
    const notification = document.createElement('div');
    notification.className = 'bg-blue-600 text-white px-4 py-2 rounded-lg shadow-lg';
    notification.textContent = message;
    
    const notificationsArea = document.getElementById('notifications');
    if (notificationsArea) {
        notificationsArea.appendChild(notification);
        
        // Remove notification after 3 seconds
        setTimeout(() => {
            notification.remove();
        }, 3000);
    }
}

function sendChatMessage(text) {
    if (!room || !room.localParticipant) {
        console.error('Not connected to room');
        return;
    }
    
    const encoder = new TextEncoder();
    const data = encoder.encode(JSON.stringify({
        type: 'chat',
        text: text,
        timestamp: Date.now()
    }));
    
    room.localParticipant.publishData(data, LiveKitClient.DataPacket_Kind.RELIABLE);
}

function displayChatMessage(username, message) {
    const chatMessages = document.getElementById('chat-messages');
    if (!chatMessages) return;
    
    const messageDiv = document.createElement('div');
    messageDiv.className = 'bg-gray-700 p-2 rounded';
    
    const usernameSpan = document.createElement('span');
    usernameSpan.className = 'font-bold text-blue-400';
    usernameSpan.textContent = username + ': ';
    
    const messageSpan = document.createElement('span');
    messageSpan.textContent = message;
    
    messageDiv.appendChild(usernameSpan);
    messageDiv.appendChild(messageSpan);
    
    chatMessages.appendChild(messageDiv);
    chatMessages.scrollTop = chatMessages.scrollHeight;
}

// Handle chat form submission
document.addEventListener('DOMContentLoaded', function() {
    const chatForm = document.getElementById('chat-form');
    if (chatForm) {
        chatForm.addEventListener('submit', function(e) {
            e.preventDefault();
            const input = document.getElementById('chat-input');
            const message = input.value.trim();
            
            if (message) {
                sendChatMessage(message);
                input.value = '';
            }
        });
    }
});

// Handle WebSocket messages for chat
if (typeof htmx !== 'undefined') {
    htmx.on('htmx:wsAfterMessage', function(evt) {
        const message = JSON.parse(evt.detail.message);
        
        if (message.type === 'chat') {
            displayChatMessage(message.username, message.message);
        } else if (message.type === 'participant_joined') {
            showNotification('New participant joined');
        } else if (message.type === 'participant_left') {
            showNotification('Participant left');
        }
    });
}
