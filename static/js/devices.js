// Device enumeration and management
async function enumerateDevices() {
    try {
        // Request permissions first
        await navigator.mediaDevices.getUserMedia({ video: true, audio: true });
        
        const devices = await navigator.mediaDevices.enumerateDevices();
        
        const videoDevices = devices.filter(device => device.kind === 'videoinput');
        const audioDevices = devices.filter(device => device.kind === 'audioinput');
        
        // Update video select
        const videoSelect = document.getElementById('video-select');
        if (videoSelect) {
            videoSelect.innerHTML = '';
            videoDevices.forEach(device => {
                const option = document.createElement('option');
                option.value = device.deviceId;
                option.text = device.label || `Camera ${videoSelect.length + 1}`;
                videoSelect.appendChild(option);
            });
        }
        
        // Update audio select
        const audioSelect = document.getElementById('audio-select');
        if (audioSelect) {
            audioSelect.innerHTML = '';
            audioDevices.forEach(device => {
                const option = document.createElement('option');
                option.value = device.deviceId;
                option.text = device.label || `Microphone ${audioSelect.length + 1}`;
                audioSelect.appendChild(option);
            });
        }
        
        return { videoDevices, audioDevices };
    } catch (error) {
        console.error('Failed to enumerate devices:', error);
        return { videoDevices: [], audioDevices: [] };
    }
}

// Update preview with selected device
async function updateVideoPreview(deviceId) {
    const video = document.getElementById('preview-video');
    if (!video) return;
    
    try {
        const constraints = {
            video: deviceId ? { deviceId: { exact: deviceId } } : true
        };
        
        const stream = await navigator.mediaDevices.getUserMedia(constraints);
        video.srcObject = stream;
    } catch (error) {
        console.error('Failed to update video preview:', error);
    }
}

// Initialize device selection on prejoin page
document.addEventListener('DOMContentLoaded', async () => {
    // Only run on prejoin page
    if (document.getElementById('prejoin')) {
        // Enumerate devices after a small delay to ensure elements are loaded
        setTimeout(async () => {
            await enumerateDevices();
            
            // Add change listeners
            const videoSelect = document.getElementById('video-select');
            if (videoSelect) {
                videoSelect.addEventListener('change', (e) => {
                    updateVideoPreview(e.target.value);
                });
            }
            
            // Auto-start preview
            const previewVideo = document.getElementById('preview-video');
            if (previewVideo) {
                try {
                    const stream = await navigator.mediaDevices.getUserMedia({ 
                        video: true, 
                        audio: false 
                    });
                    previewVideo.srcObject = stream;
                } catch (error) {
                    console.error('Failed to start preview:', error);
                }
            }
        }, 500);
    }
});

// Stop all tracks when leaving the page
window.addEventListener('beforeunload', () => {
    const video = document.getElementById('preview-video');
    if (video && video.srcObject) {
        video.srcObject.getTracks().forEach(track => track.stop());
    }
});