package websocket

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins in development
	},
}

// DataServiceInterface defines the interface for data operations
type DataServiceInterface interface {
	WSGetMatches() (interface{}, error)
	WSGetLiveMatches() (interface{}, error)
	WSGetMatchDetails(matchID string) (interface{}, error)
	WSGetScorecard(matchID string) (interface{}, error)
	WSGetCommentary(matchID string) (interface{}, error)
	WSGetLiveMatchData(matchID string) (interface{}, error)
	WSGetTournaments() (interface{}, error)
	WSGetSeries() (interface{}, error)
	WSGetTeams() (interface{}, error)
	WSGetTeamDetails(teamID string) (interface{}, error)
	WSGetPlayerDetails(playerID string) (interface{}, error)
	WSGetRankings() (interface{}, error)
	WSGetPlayerStats() (interface{}, error)
	WSGetStats() (interface{}, error)
	WSSubscribeToMatch(matchID, clientID string) (interface{}, error)
	WSUnsubscribeFromMatch(matchID, clientID string) (interface{}, error)
	WSGetMatchSubscribers(matchID string) (interface{}, error)
	WSForceMatchUpdate(matchID string) (interface{}, error)
	WSRefreshStaticData() (interface{}, error)
}

// Message represents a WebSocket message
type Message struct {
	Type      string      `json:"type"`
	Data      interface{} `json:"data"`
	MatchID   string      `json:"match_id,omitempty"`
	RequestID string      `json:"request_id,omitempty"`
	Error     string      `json:"error,omitempty"`
}

// Client represents a WebSocket client
type Client struct {
	ID          string
	Conn        *websocket.Conn
	Send        chan []byte
	Hub         *Hub
	Rooms       map[string]bool // Track which rooms this client has joined
	DataService DataServiceInterface
	mutex       sync.RWMutex
}

// Hub represents the WebSocket hub
type Hub struct {
	// Registered clients
	clients map[*Client]bool

	// Client lookup by ID
	clientsByID map[string]*Client

	// Room-based client organization
	rooms map[string]map[*Client]bool

	// Inbound messages from the clients
	broadcast chan []byte

	// Room-specific broadcasts
	roomBroadcast chan RoomMessage

	// Register requests from the clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Data service for handling requests
	dataService DataServiceInterface

	mutex sync.RWMutex
}

// RoomMessage represents a message to be sent to a specific room
type RoomMessage struct {
	Room    string
	Message []byte
}

// NewHub creates a new WebSocket hub
func NewHub() *Hub {
	return &Hub{
		clients:       make(map[*Client]bool),
		clientsByID:   make(map[string]*Client),
		rooms:         make(map[string]map[*Client]bool),
		broadcast:     make(chan []byte),
		roomBroadcast: make(chan RoomMessage),
		register:      make(chan *Client),
		unregister:    make(chan *Client),
	}
}

// SetDataService sets the data service for the hub
func (h *Hub) SetDataService(dataService DataServiceInterface) {
	h.dataService = dataService
}

// Run starts the hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case message := <-h.broadcast:
			h.broadcastToAll(message)

		case roomMsg := <-h.roomBroadcast:
			h.broadcastToRoom(roomMsg.Room, roomMsg.Message)
		}
	}
}

// registerClient registers a new client
func (h *Hub) registerClient(client *Client) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	// Set the data service for the client
	client.DataService = h.dataService

	h.clients[client] = true
	h.clientsByID[client.ID] = client
	log.Printf("Client %s connected. Total clients: %d", client.ID, len(h.clients))
}

// unregisterClient unregisters a client
func (h *Hub) unregisterClient(client *Client) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if _, ok := h.clients[client]; ok {
		// Remove from all rooms
		for room := range client.Rooms {
			if clients, exists := h.rooms[room]; exists {
				delete(clients, client)
				if len(clients) == 0 {
					delete(h.rooms, room)
				}
			}
		}

		delete(h.clients, client)
		delete(h.clientsByID, client.ID)
		close(client.Send)
		log.Printf("Client %s disconnected. Total clients: %d", client.ID, len(h.clients))
	}
}

// broadcastToAll sends message to all connected clients
func (h *Hub) broadcastToAll(message []byte) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	for client := range h.clients {
		select {
		case client.Send <- message:
		default:
			close(client.Send)
			delete(h.clients, client)
		}
	}
}

// broadcastToRoom sends message to all clients in a specific room
func (h *Hub) broadcastToRoom(room string, message []byte) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	if clients, exists := h.rooms[room]; exists {
		for client := range clients {
			select {
			case client.Send <- message:
			default:
				close(client.Send)
				delete(h.clients, client)
				delete(clients, client)
			}
		}
	}
}

// BroadcastToAll sends a message to all connected clients
func (h *Hub) BroadcastToAll(msgType string, data interface{}) {
	message := Message{
		Type: msgType,
		Data: data,
	}

	jsonData, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	h.broadcast <- jsonData
}

// BroadcastToRoom sends a message to clients in a specific room
func (h *Hub) BroadcastToRoom(room, msgType string, data interface{}) {
	message := Message{
		Type: msgType,
		Data: data,
	}

	jsonData, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	h.roomBroadcast <- RoomMessage{
		Room:    room,
		Message: jsonData,
	}
}

// BroadcastMatchUpdate sends match update to relevant rooms
func (h *Hub) BroadcastMatchUpdate(matchID string, data interface{}) {
	// Broadcast to general live updates room
	h.BroadcastToRoom("live", "match_update", data)
	
	// Broadcast to specific match room
	h.BroadcastToRoom("match_"+matchID, "match_update", data)
}

// BroadcastScoreUpdate sends score update
func (h *Hub) BroadcastScoreUpdate(matchID string, data interface{}) {
	h.BroadcastToRoom("match_"+matchID, "score_update", data)
}

// BroadcastCommentaryUpdate sends commentary update
func (h *Hub) BroadcastCommentaryUpdate(matchID string, data interface{}) {
	h.BroadcastToRoom("match_"+matchID, "commentary_update", data)
}

// JoinRoom adds a client to a specific room
func (h *Hub) JoinRoom(client *Client, room string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if h.rooms[room] == nil {
		h.rooms[room] = make(map[*Client]bool)
	}

	h.rooms[room][client] = true
	
	client.mutex.Lock()
	client.Rooms[room] = true
	client.mutex.Unlock()

	log.Printf("Client %s joined room %s", client.ID, room)
}

// LeaveRoom removes a client from a specific room
func (h *Hub) LeaveRoom(client *Client, room string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if clients, exists := h.rooms[room]; exists {
		delete(clients, client)
		if len(clients) == 0 {
			delete(h.rooms, room)
		}
	}

	client.mutex.Lock()
	delete(client.Rooms, room)
	client.mutex.Unlock()

	log.Printf("Client %s left room %s", client.ID, room)
}

// GetClientCount returns the number of connected clients
func (h *Hub) GetClientCount() int {
	h.mutex.RLock()
	defer h.mutex.RUnlock()
	return len(h.clients)
}

// GetRoomClientCount returns the number of clients in a specific room
func (h *Hub) GetRoomClientCount(room string) int {
	h.mutex.RLock()
	defer h.mutex.RUnlock()
	
	if clients, exists := h.rooms[room]; exists {
		return len(clients)
	}
	return 0
}

// RegisterClient registers a new client
func (h *Hub) RegisterClient(client *Client) {
	h.register <- client
}

// UnregisterClient unregisters a client
func (h *Hub) UnregisterClient(client *Client) {
	h.unregister <- client
}

// SendToClient sends a message to a specific client by ID
func (h *Hub) SendToClient(clientID string, message interface{}) error {
	h.mutex.RLock()
	client, exists := h.clientsByID[clientID]
	h.mutex.RUnlock()
	
	if !exists {
		return fmt.Errorf("client %s not found", clientID)
	}
	
	// Convert message to JSON
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %v", err)
	}
	
	// Send to client
	select {
	case client.Send <- data:
		return nil
	default:
		// Client channel is full, remove client
		h.UnregisterClient(client)
		return fmt.Errorf("client %s channel full, disconnected", clientID)
	}
}
