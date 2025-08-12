package handlers

import (
	"net/http"
	"strconv"

	"instacric-backend/internal/services"
	"instacric-backend/internal/websocket"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	gorillaws "github.com/gorilla/websocket"
)

// Handler represents the HTTP handlers
type Handler struct {
	dataService *services.DataService
	wsHub       *websocket.Hub
}

// NewHandler creates a new handler instance
func NewHandler(dataService *services.DataService, wsHub *websocket.Hub) *Handler {
	return &Handler{
		dataService: dataService,
		wsHub:       wsHub,
	}
}

// Response represents a standard API response
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

// ErrorResponse sends an error response
func (h *Handler) ErrorResponse(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, Response{
		Success: false,
		Error:   message,
	})
}

// SuccessResponse sends a success response
func (h *Handler) SuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
	})
}

// GetMatches handles GET /api/v1/matches
func (h *Handler) GetMatches(c *gin.Context) {
	matches := h.dataService.GetMatches()
	h.SuccessResponse(c, matches)
}

// GetLiveMatches handles GET /api/v1/matches/live
func (h *Handler) GetLiveMatches(c *gin.Context) {
	liveMatches := h.dataService.GetLiveMatches()
	h.SuccessResponse(c, liveMatches)
}

// GetMatchDetails handles GET /api/v1/matches/:id
func (h *Handler) GetMatchDetails(c *gin.Context) {
	matchID := c.Param("id")
	if matchID == "" {
		h.ErrorResponse(c, http.StatusBadRequest, "Match ID is required")
		return
	}

	match, err := h.dataService.GetMatch(matchID)
	if err != nil {
		h.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	h.SuccessResponse(c, match)
}

// GetScorecard handles GET /api/v1/matches/:id/scorecard
func (h *Handler) GetScorecard(c *gin.Context) {
	matchID := c.Param("id")
	if matchID == "" {
		h.ErrorResponse(c, http.StatusBadRequest, "Match ID is required")
		return
	}

	scorecard, err := h.dataService.GetScorecard(matchID)
	if err != nil {
		h.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	h.SuccessResponse(c, scorecard)
}

// GetCommentary handles GET /api/v1/matches/:id/commentary
func (h *Handler) GetCommentary(c *gin.Context) {
	matchID := c.Param("id")
	if matchID == "" {
		h.ErrorResponse(c, http.StatusBadRequest, "Match ID is required")
		return
	}

	commentary, err := h.dataService.GetCommentary(matchID)
	if err != nil {
		h.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	h.SuccessResponse(c, commentary)
}

// GetLiveMatchData handles GET /api/v1/matches/:id/live
func (h *Handler) GetLiveMatchData(c *gin.Context) {
	matchID := c.Param("id")
	if matchID == "" {
		h.ErrorResponse(c, http.StatusBadRequest, "Match ID is required")
		return
	}

	liveData, err := h.dataService.GetLiveMatchData(matchID)
	if err != nil {
		h.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	h.SuccessResponse(c, liveData)
}

// GetTournaments handles GET /api/v1/tournaments
func (h *Handler) GetTournaments(c *gin.Context) {
	tournaments := h.dataService.GetTournaments()
	h.SuccessResponse(c, tournaments)
}

// GetSeries handles GET /api/v1/series
func (h *Handler) GetSeries(c *gin.Context) {
	series := h.dataService.GetSeries()
	h.SuccessResponse(c, series)
}

// GetTeams handles GET /api/v1/teams
func (h *Handler) GetTeams(c *gin.Context) {
	teams := h.dataService.GetTeams()
	h.SuccessResponse(c, teams)
}

// GetTeamDetails handles GET /api/v1/teams/:id
func (h *Handler) GetTeamDetails(c *gin.Context) {
	teamID := c.Param("id")
	if teamID == "" {
		h.ErrorResponse(c, http.StatusBadRequest, "Team ID is required")
		return
	}

	team, err := h.dataService.GetTeam(teamID)
	if err != nil {
		h.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	h.SuccessResponse(c, team)
}

// GetPlayerDetails handles GET /api/v1/players/:id
func (h *Handler) GetPlayerDetails(c *gin.Context) {
	playerID := c.Param("id")
	if playerID == "" {
		h.ErrorResponse(c, http.StatusBadRequest, "Player ID is required")
		return
	}

	player, err := h.dataService.GetPlayer(playerID)
	if err != nil {
		h.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	h.SuccessResponse(c, player)
}

// GetPlayerStats handles GET /api/v1/stats/players
func (h *Handler) GetPlayerStats(c *gin.Context) {
	playerID := c.Query("player_id")
	if playerID == "" {
		h.ErrorResponse(c, http.StatusBadRequest, "Player ID is required")
		return
	}

	stats, err := h.dataService.GetPlayerStats(playerID)
	if err != nil {
		h.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	h.SuccessResponse(c, stats)
}

// GetRankings handles GET /api/v1/stats/rankings
func (h *Handler) GetRankings(c *gin.Context) {
	category := c.Query("category")
	format := c.Query("format")

	if category == "" {
		category = "teams"
	}
	if format == "" {
		format = "test"
	}

	rankings, err := h.dataService.GetRankings(category, format)
	if err != nil {
		h.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	h.SuccessResponse(c, rankings)
}

// HandleWebSocket handles WebSocket connections
func (h *Handler) HandleWebSocket(c *gin.Context) {
	upgrader := gorillaws.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true // Allow all origins in development
		},
	}
	
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to upgrade connection to WebSocket",
		})
		return
	}

	// Generate unique client ID
	clientID := uuid.New().String()

	// Create new client
	client := websocket.NewClient(conn, h.wsHub, clientID)

	// Register client with hub
	h.wsHub.RegisterClient(client)

	// Start client goroutines
	go client.WritePump()
	go client.ReadPump()
}

// GetStats handles GET /api/v1/stats - General statistics endpoint
func (h *Handler) GetStats(c *gin.Context) {
	staticInfo := h.dataService.GetStaticDataInfo()
	
	stats := map[string]interface{}{
		"total_matches":     len(h.dataService.GetMatches()),
		"live_matches":      len(h.dataService.GetLiveMatches()),
		"connected_clients": h.wsHub.GetClientCount(),
		"tournaments":       len(h.dataService.GetTournaments()),
		"series":           len(h.dataService.GetSeries()),
		"teams":            len(h.dataService.GetTeams()),
		"static_data":      staticInfo,
	}

	h.SuccessResponse(c, stats)
}

// RefreshStaticData handles POST /api/v1/static-data/refresh - Force refresh static data
func (h *Handler) RefreshStaticData(c *gin.Context) {
	err := h.dataService.ForceRefreshStaticData()
	if err != nil {
		h.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, Response{
		Success: true,
		Message: "Static data refreshed successfully",
		Data:    h.dataService.GetStaticDataInfo(),
	})
}

// RefreshMatch handles POST /api/v1/matches/:id/refresh - Force refresh match data
func (h *Handler) RefreshMatch(c *gin.Context) {
	matchID := c.Param("id")
	if matchID == "" {
		h.ErrorResponse(c, http.StatusBadRequest, "Match ID is required")
		return
	}

	err := h.dataService.ForceRefresh(matchID)
	if err != nil {
		h.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, Response{
		Success: true,
		Message: "Match data refreshed successfully",
	})
}

// GetWebSocketStats handles GET /api/v1/websocket/stats
func (h *Handler) GetWebSocketStats(c *gin.Context) {
	stats := map[string]interface{}{
		"total_clients": h.wsHub.GetClientCount(),
		"live_room":     h.wsHub.GetRoomClientCount("live"),
	}

	// Add room-specific stats
	rooms := make(map[string]int)
	for _, match := range h.dataService.GetLiveMatches() {
		roomName := "match_" + match.ID
		rooms[roomName] = h.wsHub.GetRoomClientCount(roomName)
	}
	stats["match_rooms"] = rooms

	h.SuccessResponse(c, stats)
}

// SubscribeToMatch handles POST /api/v1/matches/:id/subscribe
func (h *Handler) SubscribeToMatch(c *gin.Context) {
	matchID := c.Param("id")
	if matchID == "" {
		h.ErrorResponse(c, http.StatusBadRequest, "Match ID is required")
		return
	}
	
	// Get client ID from query parameter or generate one
	clientID := c.Query("client_id")
	if clientID == "" {
		clientID = uuid.New().String()
	}
	
	err := h.dataService.SubscribeToMatch(clientID, matchID)
	if err != nil {
		h.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}
	
	response := map[string]interface{}{
		"client_id": clientID,
		"match_id":  matchID,
		"message":   "Successfully subscribed to match updates",
		"websocket_url": "/ws?client_id=" + clientID,
	}
	
	h.SuccessResponse(c, response)
}

// UnsubscribeFromMatch handles DELETE /api/v1/matches/:id/subscribe
func (h *Handler) UnsubscribeFromMatch(c *gin.Context) {
	matchID := c.Param("id")
	clientID := c.Query("client_id")
	
	if matchID == "" {
		h.ErrorResponse(c, http.StatusBadRequest, "Match ID is required")
		return
	}
	
	if clientID == "" {
		h.ErrorResponse(c, http.StatusBadRequest, "Client ID is required")
		return
	}
	
	h.dataService.UnsubscribeFromMatch(clientID, matchID)
	
	response := map[string]interface{}{
		"client_id": clientID,
		"match_id":  matchID,
		"message":   "Successfully unsubscribed from match updates",
	}
	
	h.SuccessResponse(c, response)
}

// GetMatchSubscribers handles GET /api/v1/matches/:id/subscribers
func (h *Handler) GetMatchSubscribers(c *gin.Context) {
	matchID := c.Param("id")
	if matchID == "" {
		h.ErrorResponse(c, http.StatusBadRequest, "Match ID is required")
		return
	}
	
	subscribers := h.dataService.GetMatchSubscribers(matchID)
	
	response := map[string]interface{}{
		"match_id":         matchID,
		"subscriber_count": len(subscribers),
		"subscribers":      subscribers,
	}
	
	h.SuccessResponse(c, response)
}

// ForceMatchUpdate handles POST /api/v1/matches/:id/update
func (h *Handler) ForceMatchUpdate(c *gin.Context) {
	matchID := c.Param("id")
	if matchID == "" {
		h.ErrorResponse(c, http.StatusBadRequest, "Match ID is required")
		return
	}
	
	// Force update match data
	intMatchID, err := strconv.Atoi(matchID)
	if err != nil {
		h.ErrorResponse(c, http.StatusBadRequest, "Invalid match ID format")
		return
	}
	
	// Fetch latest match data
	match, err := h.dataService.FetchMatchUpdate(intMatchID)
	if err != nil {
		h.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch match update: " + err.Error())
		return
	}
	
	response := map[string]interface{}{
		"match_id": matchID,
		"message":  "Match data updated successfully",
		"data":     match,
	}
	
	h.SuccessResponse(c, response)
}
