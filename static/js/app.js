// LiveKit WebRTC Application
console.log('app.js loaded');

// The global variable is LivekitClient (with lowercase 'k')
if (typeof window.LivekitClient !== 'undefined') {
    console.log('Found LivekitClient, creating alias LiveKitClient');
    window.LiveKitClient = window.LivekitClient;
} else {
    console.error('LivekitClient not found!');
}

let room;
let localParticipant;
let currentLayout = 'auto';
let meetingStartTime = null;
let timerInterval = null;

// UI Helper Functions
function switchTab(tabName) {
    console.log('Switching to tab:', tabName);
    
    // Hide all panels
    const participantsPanel = document.getElementById('participants-panel');
    const chatPanel = document.getElementById('chat-panel');
    
    if (participantsPanel) participantsPanel.classList.add('hidden');
    if (chatPanel) chatPanel.classList.add('hidden');
    
    // Show selected panel
    if (tabName === 'chat' && chatPanel) {
        chatPanel.classList.remove('hidden');
    } else if (tabName === 'participants' && participantsPanel) {
        participantsPanel.classList.remove('hidden');
    }
    
    // Update tab buttons
    const tabButtons = document.querySelectorAll('.tab-button');
    tabButtons.forEach(button => {
        button.classList.remove('bg-gray-700', 'text-white');
        button.classList.add('bg-gray-800', 'text-gray-400');
    });
    
    // Highlight selected tab button
    const selectedButton = document.querySelector(`[onclick*="${tabName}"]`);
    if (selectedButton) {
        selectedButton.classList.remove('bg-gray-800', 'text-gray-400');
        selectedButton.classList.add('bg-gray-700', 'text-white');
    }
}

function toggleOptions() {
    console.log('Toggling options menu');
    const optionsMenu = document.getElementById('options-menu');
    if (optionsMenu) {
        optionsMenu.classList.toggle('hidden');
    }
}

function toggleSidebar() {
    console.log('Toggling sidebar');
    const sidebar = document.getElementById('sidebar');
    if (sidebar) {
        sidebar.classList.toggle('translate-x-full');
    }
}

// Initialize LiveKit connection
async function initializeLiveKit(token, wsUrl, roomName) {
    try {
        console.log('Starting LiveKit initialization...');
        console.log('Token:', token ? 'Present' : 'Missing');
        console.log('WS URL:', wsUrl);
        console.log('Room Name:', roomName);
        
        // Check if LiveKit client is loaded (handle both LiveKitClient and LivekitClient)
        if (typeof LiveKitClient === 'undefined') {
            console.error('LiveKitClient is undefined, checking for LivekitClient...');
            if (typeof window.LivekitClient !== 'undefined') {
                console.log('LivekitClient found, using it');
                window.LiveKitClient = window.LivekitClient;
            } else {
                throw new Error('LiveKit Client library not loaded. Please refresh the page.');
            }
        }
        
        console.log('LiveKit Client loaded, creating room...');
        
        // Create room instance
        room = new LiveKitClient.Room({
            adaptiveStream: true,
            dynacast: true,
            videoCaptureDefaults: {
                resolution: LiveKitClient.VideoPresets.h720.resolution,
            },
        });
        
        console.log('Room instance created, setting up event handlers...');
        
        // Setup event handlers
        setupRoomEventHandlers();
        
        console.log('Connecting to room with token...');
        
        // Connect to room
        await room.connect(wsUrl, token);
        console.log('Connected to room:', roomName);
        
        // Update connection status
        updateConnectionStatus('connected');
        
        // Start meeting timer
        startMeetingTimer();
        
        // Get local participant
        localParticipant = room.localParticipant;
        console.log('Local participant:', localParticipant);
        
        // Enable camera and microphone with proper error handling
        console.log('Requesting camera and microphone permissions...');
        
        // Detect if on mobile device
        const isMobile = /Android|webOS|iPhone|iPad|iPod|BlackBerry|IEMobile|Opera Mini/i.test(navigator.userAgent);
        console.log('Is mobile device:', isMobile);
        
        // Function to enable camera with retries
        const enableCamera = async () => {
            try {
                console.log('Attempting to enable camera...');
                
                // On mobile, sometimes we need to request permission first
                if (isMobile && navigator.mediaDevices && navigator.mediaDevices.getUserMedia) {
                    try {
                        console.log('Requesting camera permission on mobile...');
                        const constraints = {
                            video: {
                                facingMode: 'user',
                                width: { ideal: 640 },
                                height: { ideal: 480 }
                            }
                        };
                        const stream = await navigator.mediaDevices.getUserMedia(constraints);
                        console.log('Got camera stream, stopping test stream...');
                        stream.getTracks().forEach(track => track.stop());
                    } catch (permErr) {
                        console.warn('Could not get camera permission:', permErr);
                    }
                }
                
                // Now try to enable via LiveKit
                await localParticipant.setCameraEnabled(true);
                console.log('Camera enabled successfully via LiveKit');
                return true;
            } catch (error) {
                console.error('Failed to enable camera:', error);
                
                // On mobile, camera might need user interaction
                if (isMobile) {
                    console.log('Mobile device detected, camera may require user interaction');
                    // We'll let the user enable it manually via controls
                }
                return false;
            }
        };
        
        // Function to enable microphone
        const enableMicrophone = async () => {
            try {
                console.log('Attempting to enable microphone...');
                
                // On mobile, request permission first
                if (isMobile && navigator.mediaDevices && navigator.mediaDevices.getUserMedia) {
                    try {
                        console.log('Requesting microphone permission on mobile...');
                        const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
                        stream.getTracks().forEach(track => track.stop());
                    } catch (permErr) {
                        console.warn('Could not get microphone permission:', permErr);
                    }
                }
                
                await localParticipant.setMicrophoneEnabled(true);
                console.log('Microphone enabled successfully');
                return true;
            } catch (error) {
                console.error('Failed to enable microphone:', error);
                return false;
            }
        };
        
        // Try to enable both devices
        const cameraEnabled = await enableCamera();
        const micEnabled = await enableMicrophone();
        
        // If on mobile and camera failed, show a message
        if (isMobile && !cameraEnabled) {
            console.log('Camera not enabled on mobile, user can enable manually');
            // Could show a notification to the user here
        }
        
        // Wait a moment for tracks to be published
        setTimeout(() => {
            console.log('Delayed display of local video...');
            displayLocalVideo();
        }, 500);
        
        // Display local video immediately (in case tracks are already available)
        displayLocalVideo();
        
        // Setup control handlers
        setupControlHandlers();
        
        // Display existing participants
        if (room.participants && room.participants.size > 0) {
            room.participants.forEach(participant => {
                handleParticipantConnected(participant);
            });
        }
        
        // Update participant count
        updateParticipantCount();
        
        console.log('LiveKit initialization complete!');
        
    } catch (error) {
        console.error('Failed to connect to LiveKit:', error);
        console.error('Error stack:', error.stack);
        alert('Failed to connect to room: ' + error.message);
    }
}

// Setup room event handlers
function setupRoomEventHandlers() {
    room.on(LiveKitClient.RoomEvent.TrackSubscribed, handleTrackSubscribed);
    room.on(LiveKitClient.RoomEvent.TrackUnsubscribed, handleTrackUnsubscribed);
    room.on(LiveKitClient.RoomEvent.ParticipantConnected, handleParticipantConnected);
    room.on(LiveKitClient.RoomEvent.ParticipantDisconnected, handleParticipantDisconnected);
    room.on(LiveKitClient.RoomEvent.DataReceived, handleDataReceived);
    room.on(LiveKitClient.RoomEvent.ActiveSpeakersChanged, handleActiveSpeakersChanged);
    room.on(LiveKitClient.RoomEvent.ConnectionQualityChanged, handleConnectionQualityChanged);
    
    // Listen for transcription events from agents
    room.on(LiveKitClient.RoomEvent.TranscriptionReceived, (segments, participant) => {
        console.log('Transcription received from:', participant?.identity);
        segments.forEach(segment => {
            if (segment.final) {
                const sender = participant?.identity || 'Agent';
                displayChatMessage(sender, segment.text, false);
                addTranscript(sender, segment.text);
            }
        });
    });
    room.on(LiveKitClient.RoomEvent.Disconnected, handleDisconnected);
    room.on(LiveKitClient.RoomEvent.Reconnecting, () => updateConnectionStatus('connecting'));
    room.on(LiveKitClient.RoomEvent.Reconnected, () => updateConnectionStatus('connected'));
    
    // Also listen for local track events
    room.on(LiveKitClient.RoomEvent.LocalTrackPublished, handleLocalTrackPublished);
    room.on(LiveKitClient.RoomEvent.LocalTrackUnpublished, handleLocalTrackUnpublished);
}

// Handle track subscribed
function handleTrackSubscribed(track, publication, participant) {
    console.log('Track subscribed:', track.kind, participant.identity, 'SID:', participant.sid);
    
    if (track.kind === 'video' || track.kind === 'audio') {
        const element = track.attach();
        console.log('Attached element:', element);
        
        if (track.kind === 'video') {
            element.classList.add('w-full', 'h-full', 'object-cover', 'rounded-lg');
            
            let container = document.getElementById(`participant-${participant.sid}`);
            if (!container) {
                container = createParticipantContainer(participant);
                const grid = document.getElementById('video-grid');
                if (grid) {
                    grid.appendChild(container);
                    console.log('Created container for participant:', participant.identity);
                }
            }
            
            // Get video wrapper and clear existing content
            const videoWrapper = container.querySelector('.video-wrapper');
            if (videoWrapper) {
                // Clear any placeholder or existing video
                videoWrapper.innerHTML = '';
                videoWrapper.appendChild(element);
                console.log('Video element added to container for:', participant.identity);
            }
        } else if (track.kind === 'audio') {
            // Audio elements are hidden but important for hearing remote participants
            element.style.display = 'none';
            // Ensure audio plays (needed for some browsers)
            element.volume = 1.0;
            element.muted = false;
            
            // Add an ID to find it later if needed
            element.id = `audio-${participant.sid}`;
            element.setAttribute('data-participant', participant.identity);
            
            document.body.appendChild(element);
            
            // Log audio element state
            console.log('Audio element state:', {
                paused: element.paused,
                muted: element.muted,
                volume: element.volume,
                readyState: element.readyState,
                srcObject: element.srcObject
            });
            
            // Force play on user interaction if needed
            const playAudio = async () => {
                try {
                    await element.play();
                    console.log('Audio playback started for:', participant.identity);
                    
                    // Double-check audio is not muted
                    if (element.muted) {
                        console.warn('Audio was muted, unmuting...');
                        element.muted = false;
                    }
                } catch (e) {
                    console.warn('Audio autoplay blocked, will retry on user interaction:', e);
                    // Retry on next user interaction
                    document.addEventListener('click', async () => {
                        try {
                            await element.play();
                            element.muted = false;
                            console.log('Audio playback started after user interaction for:', participant.identity);
                        } catch (err) {
                            console.error('Failed to play audio:', err);
                        }
                    }, { once: true });
                }
            };
            playAudio();
            
            console.log('Audio track attached for:', participant.identity);
        }
    }
}

// Handle track unsubscribed
function handleTrackUnsubscribed(track, publication, participant) {
    console.log('Track unsubscribed:', track.kind, participant.identity);
    track.detach();
    
    if (track.kind === 'video') {
        const container = document.getElementById(`participant-${participant.sid}`);
        if (container) {
            const videoElements = container.querySelectorAll('video');
            videoElements.forEach(el => el.remove());
            
            // Add placeholder
            const videoWrapper = container.querySelector('.video-wrapper') || container;
            videoWrapper.innerHTML = '<div class="video-placeholder absolute inset-0 flex items-center justify-center bg-gray-900"><span class="text-6xl text-gray-600">👤</span></div>';
        }
    }
}

// Handle data messages received
function handleDataReceived(payload, participant) {
    console.log('Data received from participant:', participant?.identity || 'server');
    
    try {
        // Decode the payload if it's a Uint8Array
        let data;
        if (payload instanceof Uint8Array) {
            const decoder = new TextDecoder();
            const jsonString = decoder.decode(payload);
            data = JSON.parse(jsonString);
        } else if (typeof payload === 'string') {
            data = JSON.parse(payload);
        } else {
            data = payload;
        }
        
        console.log('Parsed data message:', data);
        
        // Check if this is for PT assessment
        if (window.location.pathname.includes('pt-assessment')) {
            handlePTAssessmentData(data);
        }
        
        // Dispatch a custom event for other handlers
        window.dispatchEvent(new CustomEvent('livekit-data-received', {
            detail: { data, participant }
        }));
        
    } catch (error) {
        console.error('Error parsing data message:', error);
    }
}

// Handle PT Assessment specific data
function handlePTAssessmentData(data) {
    console.log('PT Assessment data:', data);
    
    // Mark agent as connected
    window.agentConnected = true;
    
    // Handle different message types
    switch(data.type) {
        case 'agent_ready':
            console.log('Agent is ready!');
            handleAgentReady(data);
            break;
            
        case 'assessment_started':
            console.log('Assessment started');
            handleAssessmentStarted(data);
            break;
            
        case 'current_question':
            console.log('New question received:', data.question);
            handleNewQuestion(data);
            break;
            
        case 'assessment_complete':
            console.log('Assessment complete');
            handleAssessmentComplete(data);
            break;
            
        default:
            console.log('Unknown PT assessment message type:', data.type);
    }
}

// Handle agent ready message
function handleAgentReady(data) {
    // Update UI to show agent is connected
    const questionCard = document.getElementById('current-question');
    if (questionCard) {
        questionCard.innerHTML = `
            <div class="text-center">
                <div class="mb-4">
                    <div class="w-16 h-16 mx-auto mb-4 bg-green-500/20 rounded-full flex items-center justify-center">
                        <span class="text-2xl">✅</span>
                    </div>
                    <h3 class="text-xl font-semibold text-green-400 mb-2">AI Agent Connected</h3>
                    <p class="text-gray-400">The assessment will begin shortly...</p>
                </div>
            </div>
        `;
    }
    
    // Update AI state
    const stateEl = document.getElementById('ai-state');
    if (stateEl) {
        stateEl.textContent = 'Ready';
        stateEl.classList.add('text-green-400');
    }
}

// Handle assessment started
function handleAssessmentStarted(data) {
    console.log('Assessment mode:', data.mode);
    console.log('Total questions:', data.total_questions);
    
    // Update progress display
    const progressText = document.getElementById('progress-text');
    if (progressText && data.total_questions) {
        progressText.textContent = `0 of ${data.total_questions} questions`;
    }
}

// Handle new question
function handleNewQuestion(data) {
    // Update current question display
    const questionEl = document.getElementById('current-question');
    const categoryEl = document.getElementById('question-category');
    
    if (questionEl) {
        questionEl.innerHTML = `
            <div class="text-xl text-white">
                ${data.question}
            </div>
        `;
        questionEl.classList.add('animate-fade-in');
    }
    
    if (categoryEl && data.category) {
        categoryEl.textContent = 'Category: ' + data.category.replace(/_/g, ' ');
    }
    
    // Update progress
    if (data.question_id && data.total_questions) {
        const progress = ((data.question_id - 1) / data.total_questions) * 100;
        const progressBar = document.getElementById('assessment-progress');
        const progressText = document.getElementById('progress-text');
        
        if (progressBar) {
            progressBar.style.width = progress + '%';
        }
        
        if (progressText) {
            progressText.textContent = `${data.question_id} of ${data.total_questions} questions`;
        }
    }
    
    // Update AI state to speaking
    const stateEl = document.getElementById('ai-state');
    if (stateEl) {
        stateEl.textContent = 'Speaking...';
    }
    
    // Add to transcript
    const transcript = document.getElementById('transcript-content');
    if (transcript) {
        const entry = document.createElement('div');
        entry.className = 'mb-3';
        entry.innerHTML = `
            <div class="font-semibold text-sm text-blue-400">AI Assistant:</div>
            <div class="text-gray-300 text-sm">${data.question}</div>
        `;
        transcript.appendChild(entry);
        transcript.scrollTop = transcript.scrollHeight;
    }
}

// Handle assessment complete
function handleAssessmentComplete(data) {
    const questionCard = document.getElementById('current-question');
    if (questionCard) {
        questionCard.innerHTML = `
            <div class="text-center">
                <h3 class="text-2xl font-bold text-green-400 mb-4">Assessment Complete!</h3>
                <p class="text-gray-300 mb-6">Thank you for completing the PT assessment.</p>
                ${data.summary ? `
                    <div class="text-left bg-gray-800 rounded-lg p-4">
                        <h4 class="font-semibold text-white mb-2">Summary:</h4>
                        <p class="text-sm text-gray-300">${data.summary}</p>
                    </div>
                ` : ''}
            </div>
        `;
    }
}

// Handle participant connected
function handleParticipantConnected(participant) {
    console.log('Participant connected:', participant.identity, 'SID:', participant.sid);
    
    // Check if container already exists
    if (!document.getElementById(`participant-${participant.sid}`)) {
        const container = createParticipantContainer(participant);
        const grid = document.getElementById('video-grid');
        if (grid) {
            grid.appendChild(container);
            console.log('Created container for new participant:', participant.identity);
        }
    }
    
    // Show notification
    showNotification(`${participant.identity} joined the room`);
    
    // Update participant count
    updateParticipantCount();
}

// Handle participant disconnected
function handleParticipantDisconnected(participant) {
    console.log('Participant disconnected:', participant.identity);
    
    const container = document.getElementById(`participant-${participant.sid}`);
    if (container) {
        container.remove();
    }
    
    // Show notification
    showNotification(`${participant.identity} left the room`);
    
    // Update participant count
    updateParticipantCount();
}

// Handle data received
function handleDataReceived(payload, participant) {
    const decoder = new TextDecoder();
    const message = JSON.parse(decoder.decode(payload));
    console.log('Data received:', message, 'from:', participant.identity);
    
    if (message.type === 'chat') {
        displayChatMessage(participant.identity, message.text, false);
    } else if (participant.identity && participant.identity.includes('agent')) {
        // Handle PT Assessment agent messages
        handlePTAssessmentData(message);
        
        // Also display agent messages in chat
        if (message.type === 'question' || message.type === 'current_question') {
            displayChatMessage('AI Agent', message.question || message.content, false);
        } else if (message.type === 'message') {
            displayChatMessage('AI Agent', message.content, false);
        }
    }
}

// Handle PT Assessment data from Python agent
function handlePTAssessmentData(data) {
    console.log('PT Assessment data:', data);
    
    // Display agent messages in chat
    if (data.message || data.question || data.content) {
        const messageText = data.message || data.question || data.content;
        displayChatMessage('AI Agent', messageText, false);
        
        // Auto-switch to chat tab when agent sends a message
        switchTab('chat');
    }
    
    switch (data.type) {
        case 'agent_ready':
            console.log('Agent is ready:', data.message);
            // Signal that agent is connected
            if (window.agentConnected !== undefined) {
                window.agentConnected = true;
            }
            updateAssessmentStatus('Agent Ready', 'AI Agent Connected');
            break;
            
        case 'assessment_started':
            updateAssessmentStatus('Assessment Started', data.mode || 'AI Agent');
            updateProgress(0, data.total_questions || 10);
            break;
            
        case 'current_question':
            updateCurrentQuestion(data.question, data.category);
            updateProgress(data.question_id, data.total_questions || 10);
            addTranscript('AI Assistant', data.question);
            break;
            
        case 'response_recorded':
            addTranscript('You', data.response);
            break;
            
        case 'assessment_complete':
            completeAssessment(data.summary, data.responses);
            break;
            
        default:
            console.log('Unknown PT assessment message type:', data.type);
    }
}

// Update current question display
function updateCurrentQuestion(question, category) {
    const questionEl = document.getElementById('current-question');
    const categoryEl = document.getElementById('question-category');
    
    if (questionEl) {
        questionEl.textContent = question;
        questionEl.classList.add('animate-pulse');
        setTimeout(() => questionEl.classList.remove('animate-pulse'), 1000);
    }
    
    if (categoryEl) {
        categoryEl.textContent = 'Category: ' + (category || '').replace('_', ' ');
    }
}

// Update assessment progress
function updateProgress(current, total) {
    const progressBar = document.getElementById('assessment-progress');
    const progressText = document.getElementById('progress-text');
    
    const percentage = (current / total) * 100;
    
    if (progressBar) {
        progressBar.style.width = percentage + '%';
    }
    
    if (progressText) {
        progressText.textContent = `${current} of ${total} questions`;
    }
}

// Add to transcript
function addTranscript(speaker, text) {
    const transcriptEl = document.getElementById('transcript-content');
    if (!transcriptEl) return;
    
    const entry = document.createElement('div');
    entry.className = 'mb-3';
    
    const speakerColor = speaker === 'AI Assistant' ? 'text-blue-400' : 'text-green-400';
    
    entry.innerHTML = `
        <div class="font-semibold text-sm ${speakerColor}">
            ${speaker}:
        </div>
        <div class="text-gray-300 text-sm">${text}</div>
    `;
    
    transcriptEl.appendChild(entry);
    transcriptEl.scrollTop = transcriptEl.scrollHeight;
}

// Update assessment status
function updateAssessmentStatus(status, mode) {
    const statusEl = document.getElementById('ai-state');
    if (statusEl) {
        statusEl.textContent = status;
    }
    
    // Show mode info
    if (mode) {
        console.log('Assessment mode:', mode);
    }
}

// Complete assessment
function completeAssessment(summary, responses) {
    console.log('Assessment completed!', summary);
    
    const questionCard = document.getElementById('current-question');
    if (questionCard) {
        questionCard.innerHTML = `
            <div class="text-center">
                <h3 class="text-2xl font-bold text-green-400 mb-4">Assessment Complete! ✅</h3>
                <p class="text-gray-300 mb-6">Thank you for completing the intake assessment.</p>
                <div class="text-left bg-gray-800 rounded-lg p-4 mb-4">
                    <h4 class="font-semibold text-white mb-2">AI Summary:</h4>
                    <p class="text-sm text-gray-300">${summary.ai_summary || 'Assessment data collected successfully.'}</p>
                </div>
                <button onclick="downloadAssessmentSummary()" class="px-6 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg">
                    📄 Download Summary
                </button>
            </div>
        `;
    }
    
    // Store data for download
    window.assessmentData = { summary, responses };
}

// Download assessment summary
function downloadAssessmentSummary() {
    if (!window.assessmentData) return;
    
    const data = {
        ...window.assessmentData,
        date: new Date().toISOString(),
        patient: 'Assessment Patient'
    };
    
    const dataStr = JSON.stringify(data, null, 2);
    const dataUri = 'data:application/json;charset=utf-8,' + encodeURIComponent(dataStr);
    
    const exportName = `pt-assessment-${Date.now()}.json`;
    
    const link = document.createElement('a');
    link.setAttribute('href', dataUri);
    link.setAttribute('download', exportName);
    link.click();
}

// Handle active speakers changed
function handleActiveSpeakersChanged(speakers) {
    // Remove speaking indicator from all participants
    document.querySelectorAll('.participant-container').forEach(container => {
        container.classList.remove('ring-2', 'ring-green-500');
    });
    
    // Add speaking indicator to active speakers
    speakers.forEach(participant => {
        const container = document.getElementById(`participant-${participant.sid}`);
        if (container) {
            container.classList.add('ring-2', 'ring-green-500');
        }
    });
}

// Handle connection quality changed
function handleConnectionQualityChanged(quality, participant) {
    const container = document.getElementById(`participant-${participant.sid}`);
    if (container) {
        const indicator = container.querySelector('.connection-quality');
        if (indicator) {
            indicator.textContent = getQualityIndicator(quality);
        }
    }
}

// Handle disconnected
function handleDisconnected() {
    console.log('Disconnected from room');
    updateConnectionStatus('disconnected');
    stopMeetingTimer();
    setTimeout(() => {
        window.location.href = '/';
    }, 1000);
}

// Handle local track published
function handleLocalTrackPublished(publication, participant) {
    console.log('Local track published:', publication.kind, publication);
    if (publication.kind === 'video') {
        // Add a small delay to ensure the track is fully ready
        setTimeout(() => {
            displayLocalVideo();
        }, 100);
    }
}

// Handle local track unpublished
function handleLocalTrackUnpublished(publication, participant) {
    console.log('Local track unpublished:', publication.kind);
}

// Create participant container
function createParticipantContainer(participant) {
    const container = document.createElement('div');
    container.id = `participant-${participant.sid}`;
    container.className = 'participant-container relative aspect-video bg-gray-800 rounded-lg overflow-hidden';
    
    // Video wrapper
    const videoWrapper = document.createElement('div');
    videoWrapper.className = 'video-wrapper w-full h-full';
    
    // Add placeholder initially
    videoWrapper.innerHTML = '<div class="video-placeholder absolute inset-0 flex items-center justify-center bg-gray-900"><span class="text-6xl text-gray-600">👤</span></div>';
    
    container.appendChild(videoWrapper);
    
    // Info overlay
    const overlay = document.createElement('div');
    overlay.className = 'absolute bottom-0 left-0 right-0 bg-gradient-to-t from-black/70 to-transparent p-2';
    overlay.innerHTML = `
        <div class="flex items-center justify-between">
            <span class="text-sm font-medium text-white truncate">${participant.name || participant.identity}</span>
            <div class="flex items-center space-x-1">
                <span class="connection-quality text-xs">●●●</span>
            </div>
        </div>
    `;
    container.appendChild(overlay);
    
    return container;
}

// Display local video
function displayLocalVideo() {
    try {
        console.log('Displaying local video...');
        if (!localParticipant) {
            console.log('No local participant yet');
            createLocalParticipantContainer();
            return;
        }
        
        // Create local participant container if it doesn't exist
        createLocalParticipantContainer();
        
        // Try to get video tracks - they might be in different formats depending on SDK version
        let videoTrack = null;
        
        // Try videoTrackPublications first (newer SDK)
        if (localParticipant.videoTrackPublications && localParticipant.videoTrackPublications.size > 0) {
            const publication = Array.from(localParticipant.videoTrackPublications.values())[0];
            if (publication && publication.track) {
                videoTrack = publication.track;
                console.log('Found video track from publications');
            }
        }
        
        // Try videoTracks
        if (!videoTrack && localParticipant.videoTracks && localParticipant.videoTracks.size > 0) {
            const trackInfo = Array.from(localParticipant.videoTracks.values())[0];
            if (trackInfo && trackInfo.track) {
                videoTrack = trackInfo.track;
                console.log('Found video track from videoTracks');
            } else if (trackInfo && trackInfo.mediaStreamTrack) {
                // Sometimes the track is directly a MediaStreamTrack
                videoTrack = trackInfo;
                console.log('Found MediaStreamTrack from videoTracks');
            }
        }
        
        // Try tracks map
        if (!videoTrack && localParticipant.tracks) {
            localParticipant.tracks.forEach((publication, sid) => {
                if (!videoTrack && publication.kind === 'video' && publication.track) {
                    videoTrack = publication.track;
                    console.log('Found video track from tracks map');
                }
            });
        }
        
        if (videoTrack) {
            // Get or create container
            let container = document.getElementById('participant-local');
            if (!container) {
                container = createParticipantContainer({
                    sid: 'local',
                    identity: localParticipant.identity || 'You'
                });
                container.id = 'participant-local';
                const grid = document.getElementById('video-grid');
                if (grid) {
                    grid.insertBefore(container, grid.firstChild);
                }
            }
            
            // Attach video to the container
            const videoWrapper = container.querySelector('.video-wrapper');
            if (videoWrapper) {
                let element = videoTrack.attach ? videoTrack.attach() : videoTrack;
                if (!element || !element.tagName || element.tagName !== 'VIDEO') {
                    // If attach didn't return a video element, create one
                    const video = document.createElement('video');
                    video.srcObject = new MediaStream([videoTrack]);
                    video.autoplay = true;
                    video.playsInline = true;
                    video.muted = true; // Mute to allow autoplay
                    element = video;
                }
                element.classList.add('w-full', 'h-full', 'object-cover', 'rounded-lg');
                // Clear any existing content
                videoWrapper.innerHTML = '';
                videoWrapper.appendChild(element);
                console.log('Local video attached successfully');
            }
        } else {
            console.log('No active video tracks found');
            console.log('localParticipant structure:', localParticipant);
        }
    } catch (error) {
        console.error('Error displaying local video:', error);
    }
}

// Create local participant container if needed
function createLocalParticipantContainer() {
    if (!document.getElementById('participant-local')) {
        const grid = document.getElementById('video-grid');
        if (grid && localParticipant) {
            const container = createParticipantContainer({
                sid: 'local',
                identity: localParticipant.identity || 'You'
            });
            container.id = 'participant-local';
            grid.insertBefore(container, grid.firstChild);
        }
    }
}

// Setup control handlers
function setupControlHandlers() {
    // Video toggle
    const videoBtn = document.getElementById('toggle-video');
    if (videoBtn) {
        videoBtn.onclick = toggleVideo;
    }
    
    // Audio toggle
    const audioBtn = document.getElementById('toggle-audio');
    if (audioBtn) {
        audioBtn.onclick = toggleAudio;
    }
    
    // Screen share toggle
    const screenBtn = document.getElementById('toggle-screen');
    if (screenBtn) {
        screenBtn.onclick = toggleScreen;
    }
    
    // Leave button
    const leaveBtn = document.getElementById('leave-btn');
    if (leaveBtn) {
        leaveBtn.onclick = leaveRoom;
    }
}

// Toggle video
async function toggleVideo() {
    if (!localParticipant) {
        console.error('LocalParticipant not initialized');
        alert('Please wait for the connection to establish');
        return;
    }
    
    const enabled = localParticipant.isCameraEnabled;
    const isMobile = /Android|webOS|iPhone|iPad|iPod|BlackBerry|IEMobile|Opera Mini/i.test(navigator.userAgent);
    
    try {
        // On mobile, if camera is not enabled and we're trying to enable it, 
        // request permissions first
        if (!enabled && isMobile) {
            console.log('Mobile: Requesting camera permission before enabling...');
            try {
                const constraints = {
                    video: {
                        facingMode: 'user',
                        width: { ideal: 640 },
                        height: { ideal: 480 }
                    }
                };
                const stream = await navigator.mediaDevices.getUserMedia(constraints);
                stream.getTracks().forEach(track => track.stop());
                console.log('Mobile: Camera permission granted');
            } catch (permErr) {
                console.warn('Mobile: Could not get camera permission:', permErr);
                // Continue anyway, LiveKit might handle it
            }
        }
        
        await localParticipant.setCameraEnabled(!enabled);
        console.log(`Camera ${!enabled ? 'enabled' : 'disabled'} successfully`);
        
        // If we just enabled the camera, make sure to display it
        if (!enabled) {
            setTimeout(() => {
                displayLocalVideo();
            }, 200);
        }
        
    } catch (error) {
        console.error('Failed to toggle camera:', error);
        if (isMobile) {
            alert('Camera access denied. Please check your browser permissions and try again.');
        } else {
            alert('Failed to toggle camera: ' + error.message);
        }
        return;
    }
    
    const btn = document.getElementById('toggle-video');
    if (btn) {
        btn.dataset.enabled = !enabled;
        updateButtonState(btn, !enabled);
    }
    
    // Update local video display
    const localVideo = document.getElementById('local-video');
    const overlay = document.getElementById('video-off-overlay');
    if (localVideo && overlay) {
        if (!enabled) {
            overlay.classList.add('hidden');
        } else {
            overlay.classList.remove('hidden');
        }
    }
}

// Toggle audio
async function toggleAudio() {
    if (!localParticipant) {
        console.error('LocalParticipant not initialized');
        alert('Please wait for the connection to establish');
        return;
    }
    const enabled = localParticipant.isMicrophoneEnabled;
    await localParticipant.setMicrophoneEnabled(!enabled);
    
    const btn = document.getElementById('toggle-audio');
    if (btn) {
        btn.dataset.enabled = !enabled;
        updateButtonState(btn, !enabled);
    }
}

// Toggle screen share
async function toggleScreen() {
    if (!localParticipant) {
        console.error('LocalParticipant not initialized');
        alert('Please wait for the connection to establish');
        return;
    }
    const enabled = localParticipant.isScreenShareEnabled;
    
    try {
        await localParticipant.setScreenShareEnabled(!enabled);
        
        const btn = document.getElementById('toggle-screen');
        if (btn) {
            btn.dataset.enabled = !enabled;
            updateButtonState(btn, !enabled);
        }
    } catch (error) {
        console.error('Failed to toggle screen share:', error);
        alert('Failed to share screen: ' + error.message);
    }
}

// Leave room
function leaveRoom() {
    if (room) {
        room.disconnect();
    }
    stopMeetingTimer();
    window.location.href = '/';
}

// Update button state
function updateButtonState(button, enabled) {
    if (enabled) {
        button.classList.remove('bg-gray-700', 'hover:bg-gray-600');
        button.classList.add('bg-blue-600', 'hover:bg-blue-700');
    } else {
        button.classList.remove('bg-blue-600', 'hover:bg-blue-700');
        button.classList.add('bg-gray-700', 'hover:bg-gray-600');
    }
}

// Change layout
function changeLayout(layout) {
    currentLayout = layout;
    const grid = document.getElementById('video-grid');
    if (!grid) return;
    
    // Remove existing layout classes
    grid.className = grid.className.replace(/grid-cols-\d+|md:grid-cols-\d+|flex|space-x-\d+/g, '');
    
    switch (layout) {
        case 'grid':
            grid.classList.add('grid', 'gap-4', 'grid-cols-2', 'md:grid-cols-3');
            break;
        case 'focus':
            // Implement focus layout
            grid.classList.add('grid', 'gap-4', 'grid-cols-1');
            break;
        case 'carousel':
            grid.classList.add('flex', 'space-x-4', 'overflow-x-auto');
            break;
        default: // auto
            const count = grid.children.length;
            if (count <= 2) {
                grid.classList.add('grid', 'gap-4', 'grid-cols-1', 'md:grid-cols-2');
            } else if (count <= 4) {
                grid.classList.add('grid', 'gap-4', 'grid-cols-2');
            } else {
                grid.classList.add('grid', 'gap-4', 'grid-cols-2', 'md:grid-cols-3');
            }
    }
}

// Toggle chat
function toggleChat() {
    const chatPanel = document.getElementById('chat-panel');
    const videoContainer = document.getElementById('video-container');
    
    if (chatPanel) {
        chatPanel.classList.toggle('hidden');
        if (videoContainer) {
            videoContainer.classList.toggle('flex-1');
            videoContainer.classList.toggle('w-full');
        }
    }
}

// Send chat message
function sendChatMessage(text) {
    if (!text || !room) return;
    
    const encoder = new TextEncoder();
    const data = encoder.encode(JSON.stringify({
        type: 'chat',
        text: text,
        timestamp: Date.now()
    }));
    
    localParticipant.publishData(data, LiveKitClient.DataPacket_Kind.RELIABLE);
    
    // Display own message
    displayChatMessage('You', text, true);
}

// Display chat message
function displayChatMessage(sender, text, isOwn) {
    const messagesContainer = document.getElementById('chat-messages');
    if (!messagesContainer) return;
    
    const messageEl = document.createElement('div');
    messageEl.className = `flex flex-col ${isOwn ? 'items-end' : 'items-start'}`;
    
    const bubble = document.createElement('div');
    bubble.className = `max-w-[70%] rounded-lg p-3 ${
        isOwn ? 'bg-blue-600 text-white' : 'bg-gray-800 text-gray-100'
    }`;
    
    if (!isOwn) {
        const senderEl = document.createElement('span');
        senderEl.className = 'text-xs text-gray-400 mb-1';
        senderEl.textContent = sender;
        messageEl.appendChild(senderEl);
    }
    
    const textEl = document.createElement('p');
    textEl.className = 'text-sm';
    textEl.textContent = text;
    bubble.appendChild(textEl);
    
    messageEl.appendChild(bubble);
    
    const timeEl = document.createElement('span');
    timeEl.className = 'text-xs text-gray-500 mt-1';
    timeEl.textContent = new Date().toLocaleTimeString();
    messageEl.appendChild(timeEl);
    
    messagesContainer.appendChild(messageEl);
    messagesContainer.scrollTop = messagesContainer.scrollHeight;
    
    // Also ensure chat tab is visible when new message arrives
    const chatPanel = document.getElementById('chat-panel');
    if (chatPanel && chatPanel.classList.contains('hidden')) {
        // Flash notification or auto-switch to chat
        const chatTabBtn = document.getElementById('tab-chat');
        if (chatTabBtn) {
            chatTabBtn.classList.add('text-yellow-400');
            setTimeout(() => {
                chatTabBtn.classList.remove('text-yellow-400');
            }, 2000);
        }
    }
}

// Show notification
function showNotification(message) {
    // Could implement a toast notification system
    console.log('Notification:', message);
}

// Update participant count
function updateParticipantCount() {
    if (!room) {
        console.log('Room not initialized');
        return;
    }
    
    // Debug: Check what's in the room
    console.log('Room state:', {
        participants: room.participants,
        remoteParticipants: room.remoteParticipants,
        state: room.state,
        name: room.name
    });
    
    // Try different ways to get participant count
    let remoteCount = 0;
    if (room.remoteParticipants) {
        remoteCount = room.remoteParticipants.size;
    } else if (room.participants) {
        remoteCount = room.participants.size;
    }
    
    const totalCount = remoteCount + 1; // +1 for local participant
    
    console.log(`Participant count - Remote: ${remoteCount}, Total: ${totalCount}`);
    
    // Update all elements that show participant count
    const countElements = document.querySelectorAll('.participant-count, [id*="participant-count"]');
    countElements.forEach(el => {
        el.textContent = `${totalCount} participant${totalCount !== 1 ? 's' : ''}`;
    });
    
    // Also update the header if it exists
    const headerCount = document.querySelector('header span:last-child');
    if (headerCount && headerCount.textContent.includes('participant')) {
        headerCount.textContent = `${totalCount} participant${totalCount !== 1 ? 's' : ''}`;
    }
    
    // Update the participants panel
    updateParticipantsPanel();
}

// Update the participants panel with actual participant list
function updateParticipantsPanel() {
    const panel = document.getElementById('participants-panel');
    if (!panel) return;
    
    // Clear existing content
    panel.innerHTML = '';
    
    // Add header
    const header = document.createElement('div');
    header.className = 'flex items-center justify-between mb-4';
    header.innerHTML = `
        <h3 class="text-sm font-semibold text-gray-400 uppercase tracking-wider">In Meeting</h3>
        <span class="px-2 py-1 text-xs font-medium bg-gray-700 text-gray-300 rounded-full">
            ${(room?.remoteParticipants?.size || 0) + 1}
        </span>
    `;
    panel.appendChild(header);
    
    // Create participant list container
    const listContainer = document.createElement('div');
    listContainer.className = 'space-y-2';
    
    // Add local participant
    if (localParticipant) {
        const localItem = createParticipantListItem({
            sid: 'local',
            identity: localParticipant.identity,
            name: localParticipant.name || localParticipant.identity || 'You',
            isLocal: true,
            isMuted: localParticipant.isMicrophoneEnabled === false,
            isVideoOff: localParticipant.isCameraEnabled === false
        });
        listContainer.appendChild(localItem);
    }
    
    // Add remote participants
    if (room?.remoteParticipants) {
        room.remoteParticipants.forEach(participant => {
            const item = createParticipantListItem({
                sid: participant.sid,
                identity: participant.identity,
                name: participant.name || participant.identity,
                isLocal: false,
                isMuted: !participant.isMicrophoneEnabled,
                isVideoOff: !participant.isCameraEnabled,
                isSpeaking: participant.isSpeaking
            });
            listContainer.appendChild(item);
        });
    }
    
    panel.appendChild(listContainer);
}

// Create a participant list item for the sidebar
function createParticipantListItem(participant) {
    const item = document.createElement('div');
    item.className = 'flex items-center space-x-3 p-2 rounded-lg bg-gray-800/50';
    item.id = `participant-list-${participant.sid}`;
    
    // Avatar/Icon
    const avatar = document.createElement('div');
    avatar.className = 'w-8 h-8 rounded-full bg-gray-700 flex items-center justify-center text-sm font-medium text-white';
    avatar.textContent = (participant.name || participant.identity || '?')[0].toUpperCase();
    
    // Info container
    const info = document.createElement('div');
    info.className = 'flex-1 min-w-0';
    
    // Name and role
    const nameRow = document.createElement('div');
    nameRow.className = 'flex items-center space-x-2';
    
    const name = document.createElement('p');
    name.className = 'text-sm font-medium text-white truncate';
    name.textContent = participant.name || participant.identity;
    nameRow.appendChild(name);
    
    if (participant.isLocal) {
        const youBadge = document.createElement('span');
        youBadge.className = 'px-2 py-0.5 text-xs font-medium bg-blue-600 text-white rounded';
        youBadge.textContent = 'You';
        nameRow.appendChild(youBadge);
    }
    
    info.appendChild(nameRow);
    
    // Status indicators
    const statusRow = document.createElement('div');
    statusRow.className = 'flex items-center space-x-2 mt-1';
    
    if (participant.isSpeaking) {
        const speaking = document.createElement('span');
        speaking.className = 'flex items-center text-xs text-green-400';
        speaking.innerHTML = '<span class="w-2 h-2 bg-green-400 rounded-full animate-pulse mr-1"></span>Speaking';
        statusRow.appendChild(speaking);
    }
    
    if (participant.isMuted) {
        const muted = document.createElement('span');
        muted.className = 'text-xs text-gray-500';
        muted.innerHTML = '🔇';
        statusRow.appendChild(muted);
    }
    
    if (participant.isVideoOff) {
        const videoOff = document.createElement('span');
        videoOff.className = 'text-xs text-gray-500';
        videoOff.innerHTML = '📹';
        statusRow.appendChild(videoOff);
    }
    
    if (statusRow.children.length > 0) {
        info.appendChild(statusRow);
    }
    
    item.appendChild(avatar);
    item.appendChild(info);
    
    return item;
}

// Get quality indicator
function getQualityIndicator(quality) {
    switch (quality) {
        case LiveKitClient.ConnectionQuality.Excellent:
            return '●●●';
        case LiveKitClient.ConnectionQuality.Good:
            return '●●○';
        case LiveKitClient.ConnectionQuality.Poor:
            return '●○○';
        default:
            return '○○○';
    }
}

// Pre-join setup functions
async function testVideo() {
    const video = document.getElementById('preview-video');
    if (!video) return;
    
    try {
        const stream = await navigator.mediaDevices.getUserMedia({ video: true });
        video.srcObject = stream;
    } catch (error) {
        console.error('Failed to access camera:', error);
        alert('Failed to access camera: ' + error.message);
    }
}

async function testAudio() {
    try {
        const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
        // Could implement audio level meter here
        alert('Microphone is working!');
        stream.getTracks().forEach(track => track.stop());
    } catch (error) {
        console.error('Failed to access microphone:', error);
        alert('Failed to access microphone: ' + error.message);
    }
}

// Update connection status
function updateConnectionStatus(status) {
    console.log('Updating connection status to:', status);
    
    // Find all connection status badges
    const statusBadges = document.querySelectorAll('.bg-gray-800 .text-gray-400');
    statusBadges.forEach(badge => {
        if (badge.textContent === 'Connecting...' || badge.textContent === 'Connected' || badge.textContent === 'Disconnected') {
            // Update text
            let text = 'Unknown';
            switch (status) {
                case 'connected':
                    text = 'Connected';
                    break;
                case 'connecting':
                    text = 'Connecting...';
                    break;
                case 'disconnected':
                    text = 'Disconnected';
                    break;
            }
            badge.textContent = text;
            
            // Update indicator color
            const indicator = badge.previousElementSibling;
            if (indicator && indicator.classList.contains('w-2')) {
                indicator.className = 'w-2 h-2 rounded-full ';
                switch (status) {
                    case 'connected':
                        indicator.className += 'bg-green-500';
                        break;
                    case 'connecting':
                        indicator.className += 'bg-yellow-500';
                        break;
                    case 'disconnected':
                        indicator.className += 'bg-red-500';
                        break;
                    default:
                        indicator.className += 'bg-gray-500';
                }
            }
        }
    });
}

// Start meeting timer
function startMeetingTimer() {
    meetingStartTime = Date.now();
    
    // Clear any existing interval
    if (timerInterval) {
        clearInterval(timerInterval);
    }
    
    // Update timer every second
    timerInterval = setInterval(updateMeetingTimer, 1000);
    updateMeetingTimer(); // Initial update
}

// Update meeting timer display
function updateMeetingTimer() {
    if (!meetingStartTime) return;
    
    const elapsed = Math.floor((Date.now() - meetingStartTime) / 1000);
    const minutes = Math.floor(elapsed / 60);
    const seconds = elapsed % 60;
    
    const timerText = `${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`;
    
    const timerElement = document.getElementById('meeting-timer');
    if (timerElement) {
        timerElement.textContent = timerText;
    }
}

// Stop meeting timer
function stopMeetingTimer() {
    if (timerInterval) {
        clearInterval(timerInterval);
        timerInterval = null;
    }
    meetingStartTime = null;
}

// Initialize chat form if present
document.addEventListener('DOMContentLoaded', () => {
    const chatForm = document.getElementById('chat-form');
    if (chatForm) {
        chatForm.addEventListener('submit', (e) => {
            e.preventDefault();
            const input = document.getElementById('chat-input');
            if (input && input.value) {
                sendChatMessage(input.value);
                input.value = '';
            }
        });
    }
});