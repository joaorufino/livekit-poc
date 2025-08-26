package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"livekit-poc/pages"
	"livekit-poc/services"

	"github.com/livekit/protocol/livekit"
	g "maragu.dev/gomponents"
)

// RoomHandler handles room-related HTTP requests
type RoomHandler struct {
	livekitService *services.LiveKitService
}

// NewRoomHandler creates a new RoomHandler instance
func NewRoomHandler(lks *services.LiveKitService) *RoomHandler {
	return &RoomHandler{
		livekitService: lks,
	}
}

// RoomRequest represents common room request parameters
type RoomRequest struct {
	Room     string `json:"room"`
	Username string `json:"username"`
}

// RoomResponse represents common room response data
type RoomResponse struct {
	RoomName string `json:"room_name"`
	UserName string `json:"username"`
	Token    string `json:"token"`
	WSUrl    string `json:"ws_url"`
}

// validateRoomRequest validates that required room parameters are present
func (h *RoomHandler) validateRoomRequest(room, username string) error {
	if room == "" || username == "" {
		return fmt.Errorf("room name and username are required")
	}
	return nil
}

// parseFormRequest parses form data and returns room parameters
func (h *RoomHandler) parseFormRequest(r *http.Request) (string, string, error) {
	if err := r.ParseForm(); err != nil {
		return "", "", fmt.Errorf("failed to parse form: %w", err)
	}

	roomName := r.FormValue("room")
	userName := r.FormValue("username")

	if err := h.validateRoomRequest(roomName, userName); err != nil {
		return "", "", err
	}

	return roomName, userName, nil
}

// generateWSUrl generates the WebSocket URL for the current request
func (h *RoomHandler) generateWSUrl(r *http.Request) string {
	return fmt.Sprintf("wss://%s/rtc", r.Host)
}

// renderPage renders an HTML page with proper headers
func (h *RoomHandler) renderPage(w http.ResponseWriter, node g.Node) {
	w.Header().Set("Content-Type", "text/html")
	if err := node.Render(w); err != nil {
		log.Printf("Failed to render page: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// HandleHome renders the home page
func (h *RoomHandler) HandleHome(w http.ResponseWriter, r *http.Request) {
	h.renderPage(w, pages.HomePage())
}

// HandlePreJoin renders the pre-join page
func (h *RoomHandler) HandlePreJoin(w http.ResponseWriter, r *http.Request) {
	roomName, userName, err := h.parseFormRequest(r)
	if err != nil {
		http.Error(w, err.Error(), StatusBadRequest)
		return
	}

	h.renderPage(w, pages.PreJoinPage(roomName, userName))
}

// HandleJoinRoom handles the room join request and renders the room page
func (h *RoomHandler) HandleJoinRoom(w http.ResponseWriter, r *http.Request) {
	roomName, userName, err := h.parseFormRequest(r)
	if err != nil {
		http.Error(w, err.Error(), StatusBadRequest)
		return
	}

	// Generate LiveKit token
	token, err := h.livekitService.GenerateToken(roomName, userName, "")
	if err != nil {
		log.Printf("Failed to generate token: %v", err)
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	wsUrl := h.generateWSUrl(r)
	h.renderPage(w, pages.RoomPage(pages.RoomPageProps{
		RoomName: roomName,
		UserName: userName,
		Token:    token,
		WSUrl:    wsUrl,
	}))
}

// HandleInstantRoom creates an instant room with a random name
func (h *RoomHandler) HandleInstantRoom(w http.ResponseWriter, r *http.Request) {
	roomName := generateRoomName()
	h.renderPage(w, pages.PreJoinPage(roomName, ""))
}

// HandlePTAssessment handles Sword Health AI assessment requests
func (h *RoomHandler) HandlePTAssessment(w http.ResponseWriter, r *http.Request) {

	roomName, userName := h.generateAssessmentRoomInfo()
	wsUrl := h.generateWSUrl(r)

	// Create assessment room with agents
	if err := h.createAssessmentRoom(roomName); err != nil {
		log.Printf("Warning: Failed to create room with metadata: %v", err)
		log.Printf("Room will be auto-created when client joins, but without agent metadata")
	}

	// Generate token with agent dispatch
	token, err := h.livekitService.GenerateTokenWithAgents(
		roomName,
		userName,
		h.createAssessmentMetadata(),
		[]string{"pt_assessment", "person_agent"},
	)
	if err != nil {
		log.Printf("Failed to generate token with agent dispatch: %v", err)
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ Token generated with agents for room: %s", roomName)

	h.renderPage(w, pages.PTAssessmentPage(pages.RoomPageProps{
		RoomName: roomName,
		UserName: userName,
		Token:    token,
		WSUrl:    wsUrl,
	}))
}

// createAssessmentRoom creates a room with agent metadata for assessment
func (h *RoomHandler) createAssessmentRoom(roomName string) error {
	metadata := h.createAssessmentMetadata()
	agents := h.createAssessmentAgents(metadata)

	room, err := h.livekitService.CreateRoomWithMetadata(roomName, 10, metadata, agents)
	if err != nil {
		return fmt.Errorf("failed to create room with metadata: %w", err)
	}

	log.Printf("✅ Room created successfully: %s", room.Name)
	log.Printf("✅ Room metadata set: %s", room.Metadata)
	log.Printf("✅ Agent should be dispatched to this room")
	return nil
}

// createAssessmentMetadata creates metadata for assessment rooms
func (h *RoomHandler) createAssessmentMetadata() string {
	metadata := map[string]interface{}{
		"agent_request": map[string]interface{}{
			"agents": []string{"pt_assessment", "person_agent"},
			"type":   "assessment",
		},
		"session_type": "pt_assessment",
		"created_at":   time.Now().Format(time.RFC3339),
	}

	metadataJSON, _ := json.Marshal(metadata)
	return string(metadataJSON)
}

// createAssessmentAgents creates agent dispatch configuration
func (h *RoomHandler) createAssessmentAgents(metadata string) []*livekit.RoomAgentDispatch {
	return []*livekit.RoomAgentDispatch{
		{
			AgentName: "pt_assessment",
			Metadata:  metadata,
		},
		{
			AgentName: "person_agent",
			Metadata:  metadata,
		},
	}
}

// generateAssessmentRoomInfo generates unique room and user names for assessment
func (h *RoomHandler) generateAssessmentRoomInfo() (string, string) {
	timestamp := time.Now().Unix()
	roomName := fmt.Sprintf("pt-assessment-%d", timestamp)
	userName := fmt.Sprintf("Patient-%d", timestamp%1000)
	return roomName, userName
}

// HandleLeaveRoom handles leaving a room
func (h *RoomHandler) HandleLeaveRoom(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("HX-Redirect", "/")
	w.WriteHeader(StatusOK)
}

// HandleToken generates a LiveKit token for API requests
func (h *RoomHandler) HandleToken(w http.ResponseWriter, r *http.Request) {
	var req RoomRequest
	if err := ParseJSONBody(r, &req); err != nil {
		ErrorResponse(w, StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.validateRoomRequest(req.Room, req.Username); err != nil {
		ErrorResponse(w, StatusBadRequest, err.Error())
		return
	}

	token, err := h.livekitService.GenerateToken(req.Room, req.Username, "")
	if err != nil {
		log.Printf("Failed to generate token: %v", err)
		ErrorResponse(w, StatusInternalServerError, "Failed to generate token")
		return
	}

	resp := RoomResponse{
		RoomName: req.Room,
		UserName: req.Username,
		Token:    token,
		WSUrl:    h.generateWSUrl(r),
	}

	JSONResponse(w, StatusOK, resp)
}

// generateRoomName generates a random room name
func generateRoomName() string {
	return fmt.Sprintf("room-%d", time.Now().UnixNano()%1000000)
}
