# LiveKit WebRTC POC with Go + Gomponents

A comprehensive WebRTC video conferencing application built with Go backend, gomponents for type-safe HTML generation, HTMX for interactivity, and LiveKit for WebRTC infrastructure.

## 🚀 Features

- **Real-time Video Conferencing**: Powered by LiveKit WebRTC
- **Type-safe HTML Generation**: Using gomponents for compile-time HTML validation
- **Modern UI**: HTMX-powered interactivity with minimal JavaScript
- **WebSocket Integration**: Real-time communication for chat and room events
- **Responsive Design**: Tailwind CSS for beautiful, mobile-friendly interface
- **Room Management**: Create, join, and manage video conference rooms
- **Chat System**: Real-time text chat during video calls
- **Screen Sharing**: Built-in screen sharing capabilities
- **Participant Controls**: Mute/unmute, video on/off, leave room

## 🏗️ Architecture

```
┌─────────────┐     ┌──────────────┐     ┌─────────────┐
│   Browser   │────▶│   Go Server  │────▶│  LiveKit    │
│  HTMX + JS  │◀────│  gomponents  │◀────│   Server    │
└─────────────┘     └──────────────┘     └─────────────┘
     ↓ ↑                    ↓ ↑
     └─────WebSocket────────┘
```

## 🛠️ Tech Stack

- **Backend**: Go with standard library HTTP server
- **HTML Generation**: [gomponents](https://www.gomponents.com) (type-safe HTML components)
- **Frontend Interactivity**: [HTMX](https://htmx.org) + WebSockets
- **WebRTC**: [LiveKit](https://livekit.io) Cloud or self-hosted server
- **Styling**: [Tailwind CSS](https://tailwindcss.com) (via CDN)
- **Real-time Communication**: WebSockets for chat and room events

## 📋 Prerequisites

- Go 1.21 or later
- LiveKit server running locally or remotely
- LiveKit API credentials

## 🚀 Quick Start

### 1. Clone and Setup

```bash
git clone <your-repo>
cd livekit-poc
go mod tidy
```

### 2. Environment Configuration

Copy the environment example file and configure your LiveKit settings:

```bash
cp env.example .env
```

Edit `.env` with your LiveKit configuration:

```env
# LiveKit Configuration
LIVEKIT_URL=wss://your-project.livekit.cloud
LIVEKIT_API_KEY=your_api_key_here
LIVEKIT_API_SECRET=your_api_secret_here

# Server Configuration
PORT=8080
HOST=localhost

# Logging
LOG_LEVEL=info
```

### 3. LiveKit Server Setup

**Option A: Use LiveKit Cloud (Recommended for testing)**
- Sign up at [livekit.io](https://livekit.io)
- Get your API key and secret from the dashboard
- Use the provided WebSocket URL

**Option B: Run LiveKit locally**
- Use Docker: `docker run --rm -p 7880:7880 -p 7881:7881 livekit/livekit-server --dev`
- Or follow the [LiveKit server setup guide](https://docs.livekit.io/deploy/)

### 4. Run the Application

```bash
go run main.go
```

The server will start on `http://localhost:8080`

## 🎯 Usage

### Join a Video Conference

1. Open your browser and navigate to `http://localhost:8080`
2. Enter your name and room name
3. Click "Join Room"
4. Allow camera and microphone access when prompted
5. Start your video conference!

### Features Available

- **Video/Audio Controls**: Toggle camera and microphone
- **Screen Sharing**: Share your screen with participants
- **Chat**: Send text messages to all participants
- **Participant Management**: See who's in the room
- **Responsive Layout**: Works on desktop and mobile

## 🔌 API Endpoints

### Web Routes
- `GET /` - Home page with room join form
- `GET /room/{roomName}/{username}` - Video conference room
- `POST /room/join` - Join room endpoint

### API Endpoints
- `POST /api/token` - Generate LiveKit access token

### WebSocket Endpoints
- `GET /ws/room?room={roomName}&username={username}` - Room events
- `GET /ws/chat?room={roomName}` - Chat messages

## 🏗️ Project Structure

```
livekit-poc/
├── main.go                 # Application entry point
├── components.go           # Gomponents HTML generation
├── handlers.go             # HTTP request handlers
├── websocket.go            # WebSocket handlers
├── room_service.go         # LiveKit room management
├── go.mod                  # Go module file
├── env.example            # Environment variables template
├── README.md              # This file
├── static/                # Static assets
│   └── livekit-client.js  # Client-side LiveKit integration
└── web/                   # Web frontend (legacy)
    └── index.html         # HTML interface
```

## 🧪 Testing

### Run Tests

```bash
# Run all tests
go test ./...

# Run specific test
go test ./internal/config

# Run with coverage
go test -cover ./...
```

### Manual Testing

1. **Basic Functionality**: Join a room and verify video/audio
2. **Chat System**: Send messages between participants
3. **WebSocket**: Check real-time updates
4. **Responsive Design**: Test on different screen sizes

## 🚀 Development

### Adding New Features

1. **New API Endpoints**: Add handlers in `handlers.go`
2. **HTML Components**: Create new functions in `components.go`
3. **WebSocket Events**: Extend `websocket.go`
4. **Room Management**: Use `room_service.go`

### Code Style

- Use gomponents for all HTML generation
- Follow Go idioms and conventions
- Implement proper error handling
- Add tests for new functionality

## 🐳 Docker Deployment

### Build and Run

```bash
# Build the application
docker build -t livekit-poc .

# Run with environment variables
docker run -p 8080:8080 \
  -e LIVEKIT_API_KEY=your_key \
  -e LIVEKIT_API_SECRET=your_secret \
  -e LIVEKIT_URL=wss://your-server.livekit.cloud \
  livekit-poc
```

### Docker Compose

```bash
# Start with docker-compose
docker-compose up -d

# View logs
docker-compose logs -f app
```

## 🔧 Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `LIVEKIT_URL` | LiveKit WebSocket URL | Required |
| `LIVEKIT_API_KEY` | LiveKit API key | Required |
| `LIVEKIT_API_SECRET` | LiveKit API secret | Required |
| `PORT` | Server port | `8080` |
| `HOST` | Server host | `localhost` |
| `LOG_LEVEL` | Logging level | `info` |

## 🎨 Customization

### Styling

The application uses Tailwind CSS via CDN. To customize:

1. Replace the CDN link in `components.go`
2. Add custom CSS classes
3. Modify component styling

### LiveKit Features

Extend the LiveKit integration:

1. Add recording capabilities
2. Implement breakout rooms
3. Add file sharing
4. Custom participant permissions

## 🚨 Troubleshooting

### Common Issues

1. **"LiveKit API key and secret are required"**
   - Check your `.env` file
   - Verify environment variables are loaded

2. **WebRTC connection fails**
   - Check LiveKit server status
   - Verify API credentials
   - Check firewall settings

3. **Video not displaying**
   - Allow camera access in browser
   - Check browser console for errors
   - Verify LiveKit client SDK loading

### Debug Mode

Enable debug logging:

```bash
LOG_LEVEL=debug go run main.go
```

## 🔮 Next Steps

This POC provides a solid foundation. Consider adding:

- **User Authentication**: Secure user management
- **Database Integration**: Store room history and user data
- **Recording**: Session recording capabilities
- **Analytics**: Usage statistics and monitoring
- **Mobile App**: React Native or Flutter application
- **Advanced Features**: Breakout rooms, whiteboarding, file sharing

## 📚 Resources

- **LiveKit Documentation**: https://docs.livekit.io
- **Gomponents**: https://www.gomponents.com
- **HTMX**: https://htmx.org
- **Tailwind CSS**: https://tailwindcss.com
- **Go Web Development**: https://golang.org/doc/

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🆘 Support

For LiveKit-specific questions:
- [LiveKit Documentation](https://docs.livekit.io/)
- [LiveKit Community](https://github.com/livekit/livekit/discussions)
- [LiveKit Discord](https://discord.gg/livekit)

For Go and gomponents questions:
- [Go Documentation](https://golang.org/doc/)
- [Gomponents Documentation](https://www.gomponents.com)
# livekit-poc
