package services

import (
	"context"
	"fmt"
	"time"

	"github.com/livekit/protocol/auth"
	"github.com/livekit/protocol/livekit"
	lksdk "github.com/livekit/server-sdk-go/v2"
)

// LiveKitService handles LiveKit server operations
type LiveKitService struct {
	apiKey    string
	apiSecret string
	wsURL     string
	client    *lksdk.RoomServiceClient
}

// NewLiveKitService creates a new LiveKit service instance
func NewLiveKitService(apiKey, apiSecret, wsURL string) *LiveKitService {
	// For local dev, use http instead of ws
	httpURL := wsURL
	if wsURL == "ws://localhost:7880" || wsURL == "ws://127.0.0.1:7880" {
		httpURL = "http://127.0.0.1:7880"
	}

	client := lksdk.NewRoomServiceClient(httpURL, apiKey, apiSecret)

	return &LiveKitService{
		apiKey:    apiKey,
		apiSecret: apiSecret,
		wsURL:     wsURL,
		client:    client,
	}
}

// GenerateToken creates a JWT token for a participant to join a room
func (s *LiveKitService) GenerateToken(room, identity, metadata string) (string, error) {
	at := s.createAccessToken(room, identity, metadata)
	return at.ToJWT()
}

// GenerateTokenWithAgents creates a JWT token that dispatches multiple agents to the room
func (s *LiveKitService) GenerateTokenWithAgents(room, identity, metadata string, agents []string) (string, error) {
	agentDispatches := s.createAgentDispatches(agents)

	at := s.createAccessToken(room, identity, metadata).
		SetAgents(agentDispatches...)

	return at.ToJWT()
}

// createAccessToken creates a base access token with common configuration
func (s *LiveKitService) createAccessToken(room, identity, metadata string) *auth.AccessToken {
	at := auth.NewAccessToken(s.apiKey, s.apiSecret)

	grant := &auth.VideoGrant{
		RoomJoin:       true,
		Room:           room,
		CanPublish:     &[]bool{true}[0],
		CanSubscribe:   &[]bool{true}[0],
		CanPublishData: &[]bool{true}[0],
	}

	at.AddGrant(grant).
		SetIdentity(identity).
		SetValidFor(24 * time.Hour)

	if metadata != "" {
		at.SetMetadata(metadata)
	}

	return at
}

// createAgentDispatches creates agent dispatch configurations
func (s *LiveKitService) createAgentDispatches(agents []string) []*livekit.RoomAgentDispatch {
	var dispatches []*livekit.RoomAgentDispatch
	for _, agentName := range agents {
		dispatches = append(dispatches, &livekit.RoomAgentDispatch{
			AgentName: agentName,
			Metadata:  fmt.Sprintf(`{"role":"%s"}`, agentName),
		})
	}
	return dispatches
}

// CreateRoom creates a new room with the specified configuration
func (s *LiveKitService) CreateRoom(name string, maxParticipants uint32) (*livekit.Room, error) {
	req := &livekit.CreateRoomRequest{
		Name:            name,
		EmptyTimeout:    300, // 5 minutes
		MaxParticipants: maxParticipants,
	}

	return s.client.CreateRoom(context.Background(), req)
}

// CreateRoomWithMetadata creates a new room with metadata and agent configuration
func (s *LiveKitService) CreateRoomWithMetadata(name string, maxParticipants uint32, metadata string, agents []*livekit.RoomAgentDispatch) (*livekit.Room, error) {
	req := &livekit.CreateRoomRequest{
		Name:            name,
		EmptyTimeout:    300, // 5 minutes
		MaxParticipants: maxParticipants,
		Metadata:        metadata,
		Agents:          agents,
	}

	return s.client.CreateRoom(context.Background(), req)
}

// GetWSURL returns the WebSocket URL for client connections
func (s *LiveKitService) GetWSURL() string {
	return s.wsURL
}
