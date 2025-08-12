package websocket

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

const (
	// Time allowed to write a message to the peer.
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer.
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait.
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer.
	maxMessageSize = 2048 // Increased for larger requests
)

// IncomingMessage represents incoming WebSocket messages from clients
type IncomingMessage struct {
	Type      string      `json:"type"`
	Data      interface{} `json:"data"`
	Room      string      `json:"room,omitempty"`
	MatchID   string      `json:"match_id,omitempty"`
	ClientID  string      `json:"client_id,omitempty"`
	RequestID string      `json:"request_id,omitempty"` // For request-response tracking
	TeamID    string      `json:"team_id,omitempty"`
	PlayerID  string      `json:"player_id,omitempty"`
}

// NewClient creates a new WebSocket client
func NewClient(conn *websocket.Conn, hub *Hub, clientID string) *Client {
	return &Client{
		ID:    clientID,
		Conn:  conn,
		Send:  make(chan []byte, 256),
		Hub:   hub,
		Rooms: make(map[string]bool),
	}
}

// SetDataService sets the data service for handling data requests
func (c *Client) SetDataService(dataService DataServiceInterface) {
	c.DataService = dataService
}

// readPump pumps messages from the websocket connection to the hub
func (c *Client) ReadPump() {
	defer func() {
		c.Hub.unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(maxMessageSize)
	c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, messageBytes, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Handle incoming message
		c.handleIncomingMessage(messageBytes)
	}
}

// writePump pumps messages from the hub to the websocket connection
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued chat messages to the current websocket message.
			n := len(c.Send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.Send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleIncomingMessage processes incoming messages from clients
func (c *Client) handleIncomingMessage(messageBytes []byte) {
	var msg IncomingMessage
	if err := json.Unmarshal(messageBytes, &msg); err != nil {
		log.Printf("Error unmarshaling message: %v", err)
		return
	}

	switch msg.Type {
	// Room management messages
	case "join_room":
		if msg.Room != "" {
			c.Hub.JoinRoom(c, msg.Room)
			c.sendAck("joined_room", msg.Room)
		}

	case "leave_room":
		if msg.Room != "" {
			c.Hub.LeaveRoom(c, msg.Room)
			c.sendAck("left_room", msg.Room)
		}

	case "join_match":
		if msg.MatchID != "" {
			room := "match_" + msg.MatchID
			c.Hub.JoinRoom(c, room)
			c.sendAck("joined_match", msg.MatchID)
		}

	case "leave_match":
		if msg.MatchID != "" {
			room := "match_" + msg.MatchID
			c.Hub.LeaveRoom(c, room)
			c.sendAck("left_match", msg.MatchID)
		}

	case "join_live":
		c.Hub.JoinRoom(c, "live")
		c.sendAck("joined_live", "live")

	case "leave_live":
		c.Hub.LeaveRoom(c, "live")
		c.sendAck("left_live", "live")

	case "ping":
		c.sendPong()

	// Data request messages
	case "get_matches":
		c.handleDataRequest("get_matches", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSGetMatches()
		})

	case "get_live_matches":
		c.handleDataRequest("get_live_matches", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSGetLiveMatches()
		})

	case "get_match_details":
		c.handleDataRequest("get_match_details", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSGetMatchDetails(msg.MatchID)
		})

	case "get_scorecard":
		c.handleDataRequest("get_scorecard", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSGetScorecard(msg.MatchID)
		})

	case "get_commentary":
		c.handleDataRequest("get_commentary", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSGetCommentary(msg.MatchID)
		})

	case "get_live_match_data":
		c.handleDataRequest("get_live_match_data", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSGetLiveMatchData(msg.MatchID)
		})

	case "get_tournaments":
		c.handleDataRequest("get_tournaments", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSGetTournaments()
		})

	case "get_series":
		c.handleDataRequest("get_series", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSGetSeries()
		})

	case "get_teams":
		c.handleDataRequest("get_teams", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSGetTeams()
		})

	case "get_team_details":
		c.handleDataRequest("get_team_details", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSGetTeamDetails(msg.TeamID)
		})

	case "get_player_details":
		c.handleDataRequest("get_player_details", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSGetPlayerDetails(msg.PlayerID)
		})

	case "get_rankings":
		c.handleDataRequest("get_rankings", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSGetRankings()
		})

	case "get_player_stats":
		c.handleDataRequest("get_player_stats", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSGetPlayerStats()
		})

	case "get_stats":
		c.handleDataRequest("get_stats", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSGetStats()
		})

	case "subscribe_match":
		c.handleDataRequest("subscribe_match", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSSubscribeToMatch(msg.MatchID, msg.ClientID)
		})

	case "unsubscribe_match":
		c.handleDataRequest("unsubscribe_match", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSUnsubscribeFromMatch(msg.MatchID, msg.ClientID)
		})

	case "get_match_subscribers":
		c.handleDataRequest("get_match_subscribers", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSGetMatchSubscribers(msg.MatchID)
		})

	case "force_match_update":
		c.handleDataRequest("force_match_update", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSForceMatchUpdate(msg.MatchID)
		})

	case "refresh_static_data":
		c.handleDataRequest("refresh_static_data", msg.RequestID, func() (interface{}, error) {
			return c.DataService.WSRefreshStaticData()
		})

	default:
		log.Printf("Unknown message type: %s", msg.Type)
	}
}

// handleDataRequest handles data requests with response tracking
func (c *Client) handleDataRequest(requestType, requestID string, dataFunc func() (interface{}, error)) {
	// Execute data request
	data, err := dataFunc()
	
	var response Message
	if err != nil {
		response = Message{
			Type:      requestType + "_error",
			Error:     err.Error(),
			RequestID: requestID,
		}
	} else {
		response = Message{
			Type:      requestType + "_response",
			Data:      data,
			RequestID: requestID,
		}
	}

	jsonData, marshalErr := json.Marshal(response)
	if marshalErr != nil {
		log.Printf("Error marshaling response: %v", marshalErr)
		return
	}

	select {
	case c.Send <- jsonData:
	default:
		log.Printf("Client %s send channel is full", c.ID)
	}
}

// sendAck sends an acknowledgment message to the client
func (c *Client) sendAck(msgType, data string) {
	response := Message{
		Type: msgType,
		Data: data,
	}

	jsonData, err := json.Marshal(response)
	if err != nil {
		log.Printf("Error marshaling ack message: %v", err)
		return
	}

	select {
	case c.Send <- jsonData:
	default:
		log.Printf("Client %s send channel is full", c.ID)
	}
}

// sendPong sends a pong response
func (c *Client) sendPong() {
	response := Message{
		Type: "pong",
		Data: time.Now().Unix(),
	}

	jsonData, err := json.Marshal(response)
	if err != nil {
		log.Printf("Error marshaling pong message: %v", err)
		return
	}

	select {
	case c.Send <- jsonData:
	default:
		log.Printf("Client %s send channel is full", c.ID)
	}
}

// SendMessage sends a message directly to this client
func (c *Client) SendMessage(msgType string, data interface{}) {
	message := Message{
		Type: msgType,
		Data: data,
	}

	jsonData, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	select {
	case c.Send <- jsonData:
	default:
		log.Printf("Client %s send channel is full", c.ID)
	}
}
