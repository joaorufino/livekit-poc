/**
 * Transcript UI Handler for LiveKit Voice Agents
 * Displays real-time transcripts from agents
 */

class TranscriptUI {
    constructor(room) {
        this.room = room;
        this.transcriptContainer = null;
        this.transcriptHistory = [];
        this.init();
    }
    
    init() {
        // Create transcript UI container
        this.createTranscriptUI();
        
        // Subscribe to data messages
        this.room.on('dataReceived', (payload, participant, topic) => {
            if (topic === 'transcripts' || topic === 'agent-transcripts') {
                this.handleTranscriptData(payload);
            } else if (topic === 'agent-status') {
                this.handleAgentStatus(payload);
            } else if (topic === 'system-status') {
                this.handleSystemStatus(payload);
            }
        });
    }
    
    createTranscriptUI() {
        // Create main transcript container
        const container = document.createElement('div');
        container.id = 'transcript-container';
        container.className = 'fixed bottom-20 right-4 w-96 h-96 bg-gray-900 bg-opacity-95 rounded-lg shadow-2xl p-4 flex flex-col';
        container.innerHTML = `
            <div class="flex items-center justify-between mb-3 border-b border-gray-700 pb-2">
                <h3 class="text-white font-semibold flex items-center">
                    <span class="w-2 h-2 bg-green-500 rounded-full mr-2 animate-pulse"></span>
                    Live Transcript
                </h3>
                <button id="toggle-transcript" class="text-gray-400 hover:text-white">
                    <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"></path>
                    </svg>
                </button>
            </div>
            
            <div id="transcript-messages" class="flex-1 overflow-y-auto space-y-2 mb-3">
                <!-- Transcript messages will appear here -->
            </div>
            
            <div id="agent-status" class="border-t border-gray-700 pt-2">
                <div class="flex items-center text-sm text-gray-400">
                    <span class="w-2 h-2 bg-gray-500 rounded-full mr-2"></span>
                    <span id="status-text">Agent ready</span>
                </div>
            </div>
        `;
        
        document.body.appendChild(container);
        this.transcriptContainer = document.getElementById('transcript-messages');
        
        // Toggle transcript visibility
        document.getElementById('toggle-transcript').addEventListener('click', () => {
            this.toggleTranscript();
        });
    }
    
    handleTranscriptData(payload) {
        const decoder = new TextDecoder();
        const data = JSON.parse(decoder.decode(payload));
        
        if (data.type === 'user_speech') {
            this.addTranscriptMessage('user', data.text, data.is_final);
        } else if (data.type === 'agent_speech') {
            this.addTranscriptMessage('agent', data.text, true);
        } else if (data.type === 'agent_thinking') {
            this.showAgentThinking(data.text);
        } else if (data.type === 'transcript_update') {
            this.updateFullTranscript(data.data);
        } else if (data.type === 'transcript') {
            // Multi-agent transcript format
            this.addTranscriptMessage('user', data.text, data.is_final);
        }
    }
    
    handleAgentStatus(payload) {
        const decoder = new TextDecoder();
        const data = JSON.parse(decoder.decode(payload));
        
        const statusElement = document.getElementById('status-text');
        const statusIndicator = statusElement.previousElementSibling;
        
        if (data.status === 'thinking') {
            statusElement.textContent = 'Agent is thinking...';
            statusIndicator.className = 'w-2 h-2 bg-yellow-500 rounded-full mr-2 animate-pulse';
        } else if (data.status === 'speaking') {
            statusElement.textContent = 'Agent is speaking';
            statusIndicator.className = 'w-2 h-2 bg-green-500 rounded-full mr-2 animate-pulse';
            this.addTranscriptMessage('agent', data.content, true);
        } else {
            statusElement.textContent = 'Agent ready';
            statusIndicator.className = 'w-2 h-2 bg-gray-500 rounded-full mr-2';
        }
    }
    
    handleSystemStatus(payload) {
        const decoder = new TextDecoder();
        const data = JSON.parse(decoder.decode(payload));
        
        // Update system status indicators if needed
        console.log('System status:', data);
    }
    
    addTranscriptMessage(speaker, text, isFinal) {
        // Find or create message element
        let messageId = `transcript-${speaker}-current`;
        let messageEl = document.getElementById(messageId);
        
        if (isFinal || !messageEl) {
            // Create new message for final transcripts
            messageEl = document.createElement('div');
            messageEl.className = this.getMessageClass(speaker);
            messageEl.innerHTML = `
                <div class="flex items-start space-x-2">
                    <div class="flex-shrink-0">
                        <div class="${this.getAvatarClass(speaker)}">
                            ${speaker === 'user' ? '👤' : '🤖'}
                        </div>
                    </div>
                    <div class="flex-1">
                        <div class="text-xs text-gray-500 mb-1">${speaker === 'user' ? 'You' : 'Agent'}</div>
                        <div class="text-sm text-white">${text}</div>
                    </div>
                </div>
            `;
            
            if (isFinal) {
                // Remove temporary ID for final messages
                messageEl.id = '';
                // Remove any existing temporary message
                const tempMessage = document.getElementById(messageId);
                if (tempMessage) {
                    tempMessage.remove();
                }
            } else {
                messageEl.id = messageId;
            }
            
            this.transcriptContainer.appendChild(messageEl);
        } else {
            // Update existing temporary message
            const textEl = messageEl.querySelector('.text-white');
            textEl.textContent = text;
        }
        
        // Auto-scroll to bottom
        this.transcriptContainer.scrollTop = this.transcriptContainer.scrollHeight;
        
        // Add to history
        if (isFinal) {
            this.transcriptHistory.push({
                speaker,
                text,
                timestamp: new Date().toISOString()
            });
        }
    }
    
    showAgentThinking(text) {
        // Show thinking indicator
        const thinkingEl = document.createElement('div');
        thinkingEl.id = 'agent-thinking';
        thinkingEl.className = 'bg-gray-800 rounded-lg p-2 text-xs text-gray-400 italic';
        thinkingEl.innerHTML = `
            <div class="flex items-center space-x-2">
                <div class="flex space-x-1">
                    <div class="w-1 h-1 bg-gray-400 rounded-full animate-bounce" style="animation-delay: 0ms"></div>
                    <div class="w-1 h-1 bg-gray-400 rounded-full animate-bounce" style="animation-delay: 150ms"></div>
                    <div class="w-1 h-1 bg-gray-400 rounded-full animate-bounce" style="animation-delay: 300ms"></div>
                </div>
                <span>${text}</span>
            </div>
        `;
        
        // Remove any existing thinking indicator
        const existingThinking = document.getElementById('agent-thinking');
        if (existingThinking) {
            existingThinking.remove();
        }
        
        this.transcriptContainer.appendChild(thinkingEl);
        
        // Remove after 3 seconds
        setTimeout(() => {
            if (thinkingEl.parentNode) {
                thinkingEl.remove();
            }
        }, 3000);
    }
    
    updateFullTranscript(data) {
        // Update with full transcript if needed
        if (data.full_transcript) {
            // Could rebuild entire transcript view if needed
            console.log('Full transcript update:', data);
        }
    }
    
    getMessageClass(speaker) {
        return speaker === 'user' 
            ? 'bg-blue-900 bg-opacity-50 rounded-lg p-3 mb-2'
            : 'bg-gray-800 bg-opacity-50 rounded-lg p-3 mb-2';
    }
    
    getAvatarClass(speaker) {
        return speaker === 'user'
            ? 'w-8 h-8 bg-blue-600 rounded-full flex items-center justify-center text-sm'
            : 'w-8 h-8 bg-green-600 rounded-full flex items-center justify-center text-sm';
    }
    
    toggleTranscript() {
        const container = document.getElementById('transcript-container');
        const messagesDiv = document.getElementById('transcript-messages');
        const toggleBtn = document.getElementById('toggle-transcript');
        
        if (messagesDiv.style.display === 'none') {
            messagesDiv.style.display = 'block';
            container.classList.remove('h-16');
            container.classList.add('h-96');
            toggleBtn.innerHTML = `
                <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"></path>
                </svg>
            `;
        } else {
            messagesDiv.style.display = 'none';
            container.classList.remove('h-96');
            container.classList.add('h-16');
            toggleBtn.innerHTML = `
                <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 15l7-7 7 7"></path>
                </svg>
            `;
        }
    }
    
    exportTranscript() {
        // Export transcript as text file
        const transcript = this.transcriptHistory.map(entry => {
            const time = new Date(entry.timestamp).toLocaleTimeString();
            return `[${time}] ${entry.speaker === 'user' ? 'You' : 'Agent'}: ${entry.text}`;
        }).join('\n');
        
        const blob = new Blob([transcript], { type: 'text/plain' });
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `transcript-${new Date().toISOString()}.txt`;
        a.click();
        URL.revokeObjectURL(url);
    }
}

// Initialize when room is ready
if (typeof room !== 'undefined') {
    window.transcriptUI = new TranscriptUI(room);
}