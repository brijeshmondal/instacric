package services

import (
	"fmt"
	"log"
	"strconv"
	"sync"
	"time"

	"instacric-backend/internal/cache"
	"instacric-backend/internal/external"
	"instacric-backend/internal/models"
	"instacric-backend/internal/storage"
	"instacric-backend/internal/websocket"
)

// DataService manages cricket data operations
type DataService struct {
	cache      *cache.DataCache
	apiClient  *external.APIClient
	wsHub      *websocket.Hub
	updateMux  sync.RWMutex
	
	// Static data store for GCS integration
	staticStore *storage.StaticDataStore
	
	// Subscription management
	matchSubscriptions map[string][]string // matchID -> []clientID
	subscriptionMux    sync.RWMutex
	
	// Periodic update control
	periodicUpdateStop chan bool
	staticUpdateStop   chan bool
	isUpdating         bool
	updateInterval     time.Duration
	
	// Static data cache
	staticDataMux    sync.RWMutex
	lastStaticUpdate time.Time
}

// NewDataService creates a new data service instance
func NewDataService(cache *cache.DataCache, apiClient *external.APIClient, wsHub *websocket.Hub, staticStore *storage.StaticDataStore) *DataService {
	service := &DataService{
		cache:              cache,
		apiClient:          apiClient,
		wsHub:              wsHub,
		staticStore:        staticStore,
		matchSubscriptions: make(map[string][]string),
		periodicUpdateStop: make(chan bool),
		staticUpdateStop:   make(chan bool),
		updateInterval:     30 * time.Second, // Update every 30 seconds
	}
	
	// Start periodic updates
	go service.startPeriodicUpdates()
	
	// Start daily static data refresh
	go service.startStaticDataRefresh()
	
	// Load static data on startup
	go service.loadStaticDataOnStartup()
	
	return service
}

// SubscribeToMatch subscribes a client to match updates
func (s *DataService) SubscribeToMatch(clientID, matchID string) error {
	s.subscriptionMux.Lock()
	defer s.subscriptionMux.Unlock()
	
	// Check if match exists
	_, exists := s.cache.GetMatch(matchID)
	if !exists {
		return fmt.Errorf("match not found")
	}
	
	// Add client to match subscription
	if subscribers, exists := s.matchSubscriptions[matchID]; exists {
		// Check if client already subscribed
		for _, id := range subscribers {
			if id == clientID {
				return nil // Already subscribed
			}
		}
		s.matchSubscriptions[matchID] = append(subscribers, clientID)
	} else {
		s.matchSubscriptions[matchID] = []string{clientID}
	}
	
	log.Printf("Client %s subscribed to match %s", clientID, matchID)
	return nil
}

// UnsubscribeFromMatch unsubscribes a client from match updates
func (s *DataService) UnsubscribeFromMatch(clientID, matchID string) {
	s.subscriptionMux.Lock()
	defer s.subscriptionMux.Unlock()
	
	if subscribers, exists := s.matchSubscriptions[matchID]; exists {
		for i, id := range subscribers {
			if id == clientID {
				// Remove client from subscription list
				s.matchSubscriptions[matchID] = append(subscribers[:i], subscribers[i+1:]...)
				log.Printf("Client %s unsubscribed from match %s", clientID, matchID)
				break
			}
		}
		
		// Clean up empty subscription lists
		if len(s.matchSubscriptions[matchID]) == 0 {
			delete(s.matchSubscriptions, matchID)
		}
	}
}

// UnsubscribeClientFromAll removes a client from all match subscriptions
func (s *DataService) UnsubscribeClientFromAll(clientID string) {
	s.subscriptionMux.Lock()
	defer s.subscriptionMux.Unlock()
	
	for matchID, subscribers := range s.matchSubscriptions {
		for i, id := range subscribers {
			if id == clientID {
				s.matchSubscriptions[matchID] = append(subscribers[:i], subscribers[i+1:]...)
				log.Printf("Client %s unsubscribed from match %s", clientID, matchID)
				break
			}
		}
		
		// Clean up empty subscription lists
		if len(s.matchSubscriptions[matchID]) == 0 {
			delete(s.matchSubscriptions, matchID)
		}
	}
}

// GetMatchSubscribers returns list of clients subscribed to a match
func (s *DataService) GetMatchSubscribers(matchID string) []string {
	s.subscriptionMux.RLock()
	defer s.subscriptionMux.RUnlock()
	
	if subscribers, exists := s.matchSubscriptions[matchID]; exists {
		return append([]string(nil), subscribers...) // Return copy
	}
	return []string{}
}

// startPeriodicUpdates starts the periodic data update routine
func (s *DataService) startPeriodicUpdates() {
	s.isUpdating = true
	ticker := time.NewTicker(s.updateInterval)
	defer ticker.Stop()
	
	log.Printf("Starting periodic updates every %v", s.updateInterval)
	
	for {
		select {
		case <-ticker.C:
			s.performPeriodicUpdate()
		case <-s.periodicUpdateStop:
			log.Println("Stopping periodic updates")
			s.isUpdating = false
			return
		}
	}
}

// performPeriodicUpdate fetches and updates live match data
func (s *DataService) performPeriodicUpdate() {
	s.updateMux.Lock()
	defer s.updateMux.Unlock()
	
	log.Println("Performing periodic update...")
	
	// Fetch live matches from API
	liveMatches, err := s.apiClient.GetLiveMatches()
	if err != nil {
		log.Printf("Error fetching live matches: %v", err)
		return
	}
	
	// Update cache and broadcast changes
	for _, match := range liveMatches {
		s.updateMatchData(&match)
	}
	
	// Fetch recent matches to keep cache updated
	recentMatches, err := s.apiClient.GetRecentMatches()
	if err != nil {
		log.Printf("Error fetching recent matches: %v", err)
	} else {
		for _, match := range recentMatches {
			s.cache.SetMatch(&match)
		}
	}
	
	log.Printf("Periodic update completed. Updated %d live matches", len(liveMatches))
}

// updateMatchData updates match data and broadcasts changes
func (s *DataService) updateMatchData(newMatch *models.Match) {
	matchID := newMatch.ID
	
	// Get existing match from cache
	existingMatch, exists := s.cache.GetMatch(matchID)
	
	// Update match in cache
	s.cache.SetMatch(newMatch)
	
	// Check if there are subscribers for this match
	subscribers := s.GetMatchSubscribers(matchID)
	if len(subscribers) == 0 {
		return // No subscribers, skip broadcasting
	}
	
	// Determine what changed and broadcast updates
	var hasScoreUpdate bool
	var hasStatusUpdate bool
	
	if !exists {
		// New match
		hasScoreUpdate = true
		hasStatusUpdate = true
	} else {
		// Check for score changes (compare team scores)
		if hasScoreChanged(existingMatch, newMatch) {
			hasScoreUpdate = true
		}
		
		// Check for status changes
		if existingMatch.Status != newMatch.Status {
			hasStatusUpdate = true
		}
	}
	
	// Broadcast score updates
	if hasScoreUpdate {
		s.broadcastScoreUpdate(matchID, newMatch, subscribers)
	}
	
	// Broadcast status updates
	if hasStatusUpdate {
		s.broadcastStatusUpdate(matchID, newMatch, subscribers)
	}
	
	// Fetch and broadcast commentary updates for live matches
	if newMatch.Status == "live" || newMatch.Status == "Live" {
		s.fetchAndBroadcastCommentary(matchID, subscribers)
	}
}

// broadcastScoreUpdate broadcasts score updates to subscribers
func (s *DataService) broadcastScoreUpdate(matchID string, match *models.Match, subscribers []string) {
	message := map[string]interface{}{
		"type":     "score_update",
		"match_id": matchID,
		"data": map[string]interface{}{
			"status": match.Status,
			"teams":  match.Teams,
			"live":   match.Live,
		},
		"timestamp": time.Now().Unix(),
	}
	
	s.broadcastToSubscribers(message, subscribers)
	log.Printf("Broadcasted score update for match %s to %d subscribers", matchID, len(subscribers))
}

// broadcastStatusUpdate broadcasts status updates to subscribers
func (s *DataService) broadcastStatusUpdate(matchID string, match *models.Match, subscribers []string) {
	message := map[string]interface{}{
		"type":     "status_update",
		"match_id": matchID,
		"data": map[string]interface{}{
			"status":         match.Status,
			"datetime_gmt":   match.DateTimeGMT,
			"venue":          match.Venue,
			"match_started":  match.MatchStarted,
			"match_ended":    match.MatchEnded,
		},
		"timestamp": time.Now().Unix(),
	}
	
	s.broadcastToSubscribers(message, subscribers)
	log.Printf("Broadcasted status update for match %s to %d subscribers", matchID, len(subscribers))
}

// fetchAndBroadcastCommentary fetches latest commentary and broadcasts updates
func (s *DataService) fetchAndBroadcastCommentary(matchID string, subscribers []string) {
	intMatchID, err := strconv.Atoi(matchID)
	if err != nil {
		log.Printf("Invalid match ID for commentary: %s", matchID)
		return
	}
	
	// Fetch latest commentary
	commentary, err := s.apiClient.GetCommentary(intMatchID)
	if err != nil {
		log.Printf("Error fetching commentary for match %s: %v", matchID, err)
		return
	}
	
	// Check if commentary has updates
	existingCommentary, exists := s.cache.GetCommentary(matchID)
	if exists && len(existingCommentary.Comments) >= len(commentary.Comments) {
		return // No new commentary
	}
	
	// Update cache
	s.cache.SetCommentary(commentary)
	
	// Get latest comments (last 5)
	var latestComments []models.CommentaryItem
	if len(commentary.Comments) > 0 {
		start := len(commentary.Comments) - 5
		if start < 0 {
			start = 0
		}
		latestComments = commentary.Comments[start:]
	}
	
	// Broadcast commentary update
	message := map[string]interface{}{
		"type":     "commentary_update",
		"match_id": matchID,
		"data": map[string]interface{}{
			"latest_comments": latestComments,
			"total_comments":  len(commentary.Comments),
		},
		"timestamp": time.Now().Unix(),
	}
	
	s.broadcastToSubscribers(message, subscribers)
	log.Printf("Broadcasted commentary update for match %s to %d subscribers", matchID, len(subscribers))
}

// broadcastToSubscribers sends message to specific subscribers
func (s *DataService) broadcastToSubscribers(message map[string]interface{}, subscribers []string) {
	for _, clientID := range subscribers {
		s.wsHub.SendToClient(clientID, message)
	}
}

// StopPeriodicUpdates stops all periodic update routines
func (s *DataService) StopPeriodicUpdates() {
	close(s.periodicUpdateStop)
	close(s.staticUpdateStop)
}

// SetUpdateInterval changes the update interval
func (s *DataService) SetUpdateInterval(interval time.Duration) {
	s.updateInterval = interval
	log.Printf("Update interval changed to %v", interval)
}

// FetchMatchUpdate fetches and updates specific match data
func (s *DataService) FetchMatchUpdate(matchID int) (*models.Match, error) {
	// Fetch match details from API
	match, err := s.apiClient.GetMatchDetails(matchID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch match details: %v", err)
	}
	
	// Update cache
	s.cache.SetMatch(match)
	
	// Broadcast update to subscribers
	s.updateMatchData(match)
	
	log.Printf("Force updated match %d", matchID)
	return match, nil
}

// GetMatches returns all matches from cache
func (s *DataService) GetMatches() []*models.Match {
	return s.cache.GetAllMatches()
}

// GetLiveMatches returns live matches from cache
func (s *DataService) GetLiveMatches() []*models.Match {
	return s.cache.GetLiveMatches()
}

// GetMatch returns a specific match by ID
func (s *DataService) GetMatch(id string) (*models.Match, error) {
	match, exists := s.cache.GetMatch(id)
	if !exists {
		// For now, return not found - can be enhanced to fetch from API
		return nil, fmt.Errorf("match not found")
	}
	return match, nil
}

// GetScorecard returns scorecard for a match
func (s *DataService) GetScorecard(matchID string) (*models.Scorecard, error) {
	scorecard, exists := s.cache.GetScorecard(matchID)
	if !exists {
		// Try to fetch from external API
		intMatchID, err := strconv.Atoi(matchID)
		if err != nil {
			return nil, fmt.Errorf("invalid match ID: %v", err)
		}
		fetchedScorecard, err := s.apiClient.GetScorecard(intMatchID)
		if err != nil {
			return nil, err
		}
		s.cache.SetScorecard(fetchedScorecard)
		return fetchedScorecard, nil
	}
	return scorecard, nil
}

// GetCommentary returns commentary for a match
func (s *DataService) GetCommentary(matchID string) (*models.Commentary, error) {
	commentary, exists := s.cache.GetCommentary(matchID)
	if !exists {
		// Try to fetch from external API
		intMatchID, err := strconv.Atoi(matchID)
		if err != nil {
			return nil, fmt.Errorf("invalid match ID: %v", err)
		}
		fetchedCommentary, err := s.apiClient.GetCommentary(intMatchID)
		if err != nil {
			return nil, err
		}
		s.cache.SetCommentary(fetchedCommentary)
		return fetchedCommentary, nil
	}
	return commentary, nil
}

// GetTournaments returns all tournaments from static data store
func (s *DataService) GetTournaments() []*models.Tournament {
	if s.staticStore != nil {
		return s.staticStore.GetTournaments()
	}
	// Fallback to cache if static store not available
	return s.cache.GetAllTournaments()
}

// GetSeries returns all series from static data store
func (s *DataService) GetSeries() []*models.Series {
	if s.staticStore != nil {
		return s.staticStore.GetSeries()
	}
	// Fallback to cache if static store not available
	return s.cache.GetAllSeries()
}

// GetTeams returns all teams from static data store
func (s *DataService) GetTeams() []*models.Team {
	if s.staticStore != nil {
		return s.staticStore.GetTeams()
	}
	// Fallback to cache if static store not available
	return s.cache.GetAllTeams()
}

// GetTeam returns a specific team by ID from static data store
func (s *DataService) GetTeam(id string) (*models.Team, error) {
	if s.staticStore != nil {
		if team, exists := s.staticStore.GetTeam(id); exists {
			return team, nil
		}
	}
	
	// Fallback to cache
	team, exists := s.cache.GetTeam(id)
	if !exists {
		return nil, fmt.Errorf("team not found")
	}
	return team, nil
}

// GetPlayer returns player details from static data store
func (s *DataService) GetPlayer(id string) (*models.Player, error) {
	if s.staticStore != nil {
		if player, exists := s.staticStore.GetPlayer(id); exists {
			return player, nil
		}
	}
	
	// Fallback to cache
	player, exists := s.cache.GetPlayer(id)
	if !exists {
		return nil, fmt.Errorf("player not found")
	}
	return player, nil
}

// GetPlayerStats returns player statistics from static data store
func (s *DataService) GetPlayerStats(playerID string) (*models.PlayerStats, error) {
	if s.staticStore != nil {
		if stats, exists := s.staticStore.GetPlayerStats(playerID); exists {
			return stats, nil
		}
	}
	
	// Fallback to cache
	stats, exists := s.cache.GetPlayerStats(playerID)
	if !exists {
		return nil, fmt.Errorf("player stats not found")
	}
	return stats, nil
}

// GetRankings returns rankings from static data store
func (s *DataService) GetRankings(category, format string) (*models.Rankings, error) {
	if s.staticStore != nil {
		if rankings := s.staticStore.GetRankings(); rankings != nil {
			return rankings, nil
		}
	}
	
	// Fallback to cache
	rankings, exists := s.cache.GetRankings(category, format)
	if !exists {
		return nil, fmt.Errorf("rankings not found")
	}
	return rankings, nil
}

// UpdateLiveMatches fetches and updates live match data
func (s *DataService) UpdateLiveMatches() {
	s.updateMux.Lock()
	defer s.updateMux.Unlock()

	log.Println("Updating live matches...")

	// Fetch live matches from external API
	liveMatches, err := s.apiClient.GetLiveMatches()
	if err != nil {
		log.Printf("Error fetching live matches: %v", err)
		return
	}

	// Update cache - convert slice of models.Match to slice of *models.Match
	matchPointers := make([]*models.Match, len(liveMatches))
	for i, match := range liveMatches {
		matchPointers[i] = &match
	}
	s.cache.SetMatches(matchPointers)

	// Update cache and broadcast updates
	for _, match := range liveMatches {
		oldMatch, exists := s.cache.GetMatch(match.ID)
		s.cache.SetMatch(&match)

		// Broadcast updates if there are changes
		if !exists || s.hasMatchChanged(oldMatch, &match) {
			s.wsHub.BroadcastMatchUpdate(match.ID, &match)
			log.Printf("Broadcasting update for match: %s", match.ID)
		}

		// Update scorecard and commentary for live matches
		go s.updateLiveMatchDetails(match.ID)
	}

	log.Printf("Updated %d live matches", len(liveMatches))
}

// UpdateMatchSchedules fetches and updates match schedules
func (s *DataService) UpdateMatchSchedules() {
	s.updateMux.Lock()
	defer s.updateMux.Unlock()

	log.Println("Updating match schedules...")

	// Fetch upcoming and recent matches from external API
	upcomingMatches, err := s.apiClient.GetUpcomingMatches()
	if err != nil {
		log.Printf("Error fetching upcoming matches: %v", err)
		return
	}

	recentMatches, err := s.apiClient.GetRecentMatches()
	if err != nil {
		log.Printf("Error fetching recent matches: %v", err)
		return
	}

	// Combine matches
	allMatches := make([]*models.Match, 0, len(upcomingMatches)+len(recentMatches))
	for _, match := range upcomingMatches {
		allMatches = append(allMatches, &match)
	}
	for _, match := range recentMatches {
		allMatches = append(allMatches, &match)
	}

	// Update cache
	s.cache.SetMatches(allMatches)
	log.Printf("Updated %d matches", len(allMatches))
}

// updateLiveMatchDetails updates scorecard and commentary for a live match
func (s *DataService) updateLiveMatchDetails(matchID string) {
	// Convert string ID to int for API calls
	intMatchID, err := strconv.Atoi(matchID)
	if err != nil {
		log.Printf("Error converting match ID %s to int: %v", matchID, err)
		return
	}

	// Update scorecard
	scorecard, err := s.apiClient.GetScorecard(intMatchID)
	if err == nil {
		oldScorecard, exists := s.cache.GetScorecard(matchID)
		s.cache.SetScorecard(scorecard)

		if !exists || s.hasScorecardChanged(oldScorecard, scorecard) {
			s.wsHub.BroadcastScoreUpdate(matchID, scorecard)
		}
	}

	// Update commentary
	commentary, err := s.apiClient.GetCommentary(intMatchID)
	if err == nil {
		oldCommentary, exists := s.cache.GetCommentary(matchID)
		s.cache.SetCommentary(commentary)

		if !exists || s.hasCommentaryChanged(oldCommentary, commentary) {
			s.wsHub.BroadcastCommentaryUpdate(matchID, commentary)
		}
	}
}

// UpdateTournaments updates tournament data
func (s *DataService) UpdateTournaments() {
	log.Println("Updating tournaments...")
	// For now, tournaments are populated from match data
	log.Println("Tournament update not implemented yet")
}

// UpdateSeries updates series data
func (s *DataService) UpdateSeries() {
	log.Println("Updating series...")
	// For now, series are populated from match data
	log.Println("Series update not implemented yet")
}

// UpdateTeams updates team data
func (s *DataService) UpdateTeams() {
	log.Println("Updating teams...")
	// For now, teams are populated from match data
	log.Println("Teams update not implemented yet")
}

// Helper methods to check for changes
func (s *DataService) hasMatchChanged(old, new *models.Match) bool {
	if old == nil {
		return true
	}

	// Check key fields that indicate match updates
	return old.Status != new.Status ||
		old.LastUpdated.Before(new.LastUpdated) ||
		s.hasScoreChanged(old, new)
}

func (s *DataService) hasScoreChanged(old, new *models.Match) bool {
	if len(old.Teams) != len(new.Teams) {
		return true
	}

	for i, oldTeam := range old.Teams {
		if i < len(new.Teams) {
			newTeam := new.Teams[i]
			if (oldTeam.Score == nil) != (newTeam.Score == nil) {
				return true
			}
			if oldTeam.Score != nil && newTeam.Score != nil {
				if oldTeam.Score.Runs != newTeam.Score.Runs ||
					oldTeam.Score.Wickets != newTeam.Score.Wickets ||
					oldTeam.Score.Overs != newTeam.Score.Overs {
					return true
				}
			}
		}
	}

	return false
}

func (s *DataService) hasScorecardChanged(old, new *models.Scorecard) bool {
	if old == nil {
		return true
	}
	return old.LastUpdate.Before(new.LastUpdate)
}

func (s *DataService) hasCommentaryChanged(old, new *models.Commentary) bool {
	if old == nil {
		return true
	}
	return old.LastUpdate.Before(new.LastUpdate) || len(old.Comments) != len(new.Comments)
}

// GetLiveMatchData returns comprehensive live data for a match
func (s *DataService) GetLiveMatchData(matchID string) (map[string]interface{}, error) {
	match, err := s.GetMatch(matchID)
	if err != nil {
		return nil, err
	}

	result := map[string]interface{}{
		"match": match,
	}

	// Add scorecard if available
	if scorecard, err := s.GetScorecard(matchID); err == nil {
		result["scorecard"] = scorecard
	}

	// Add commentary if available
	if commentary, err := s.GetCommentary(matchID); err == nil {
		result["commentary"] = commentary
	}

	return result, nil
}

// ForceRefresh forces a refresh of specific match data
func (s *DataService) ForceRefresh(matchID string) error {
	// For now, just trigger an update of live matches
	log.Printf("Force refresh requested for match: %s", matchID)
	s.UpdateLiveMatches()
	return nil
}

// hasScoreChanged checks if scores have changed between two matches
func hasScoreChanged(existingMatch, newMatch *models.Match) bool {
	if len(existingMatch.Teams) != len(newMatch.Teams) {
		return true
	}
	
	for i, existingTeam := range existingMatch.Teams {
		if i >= len(newMatch.Teams) {
			return true
		}
		
		newTeam := newMatch.Teams[i]
		
		// Compare scores
		if (existingTeam.Score == nil) != (newTeam.Score == nil) {
			return true
		}
		
		if existingTeam.Score != nil && newTeam.Score != nil {
			if existingTeam.Score.Runs != newTeam.Score.Runs ||
				existingTeam.Score.Wickets != newTeam.Score.Wickets ||
				existingTeam.Score.Overs != newTeam.Score.Overs {
				return true
			}
		}
	}
	
	return false
}

// ===============================
// STATIC DATA REFRESH METHODS
// ===============================

// startStaticDataRefresh starts the daily static data refresh routine
func (s *DataService) startStaticDataRefresh() {
	// Calculate time until next midnight
	now := time.Now()
	nextMidnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	timeUntilMidnight := nextMidnight.Sub(now)
	
	log.Printf("Static data refresh scheduled for midnight (in %v)", timeUntilMidnight)
	
	// Wait until midnight for the first refresh
	select {
	case <-time.After(timeUntilMidnight):
		s.refreshStaticData()
	case <-s.staticUpdateStop:
		return
	}
	
	// Then refresh every 24 hours
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			s.refreshStaticData()
		case <-s.staticUpdateStop:
			log.Println("Stopping static data refresh")
			return
		}
	}
}

// loadStaticDataOnStartup loads static data when service starts
func (s *DataService) loadStaticDataOnStartup() {
	log.Println("Loading static data on startup...")
	
	// First, populate static data from API if GCS is empty
	if err := s.populateStaticDataIfEmpty(); err != nil {
		log.Printf("Warning: Failed to populate static data: %v", err)
	}
	
	// Load series data (fallback to cache if needed)
	if _, err := s.apiClient.GetInternationalSeries(); err != nil {
		log.Printf("Warning: Failed to load series data: %v", err)
	}
	
	// Load teams data (fallback to cache if needed)
	if _, err := s.apiClient.GetInternationalTeams(); err != nil {
		log.Printf("Warning: Failed to load teams data: %v", err)
	}
	
	// Load rankings (fallback to cache if needed)
	formats := []string{"test", "odi", "t20"}
	for _, format := range formats {
		if _, err := s.apiClient.GetPlayerRankings(format); err != nil {
			log.Printf("Warning: Failed to load %s player rankings: %v", format, err)
		}
	}
	
	// Load team rankings (fallback to cache if needed)
	matchTypes := []int{1, 2, 3} // Test, ODI, T20
	for _, matchType := range matchTypes {
		if _, err := s.apiClient.GetTeamRankings(matchType); err != nil {
			log.Printf("Warning: Failed to load team rankings for match type %d: %v", matchType, err)
		}
	}
	
	s.staticDataMux.Lock()
	s.lastStaticUpdate = time.Now()
	s.staticDataMux.Unlock()
	
	log.Println("Static data loading completed")
}

// refreshStaticData performs daily refresh of static data
func (s *DataService) refreshStaticData() {
	s.staticDataMux.Lock()
	defer s.staticDataMux.Unlock()
	
	log.Println("Starting daily static data refresh...")
	
	if err := s.apiClient.RefreshAllStaticData(); err != nil {
		log.Printf("Error refreshing static data: %v", err)
		return
	}
	
	s.lastStaticUpdate = time.Now()
	log.Println("Static data refresh completed successfully")
}

// ForceRefreshStaticData manually triggers static data refresh
func (s *DataService) ForceRefreshStaticData() error {
	log.Println("Forcing static data refresh...")
	
	s.staticDataMux.Lock()
	defer s.staticDataMux.Unlock()
	
	if err := s.apiClient.RefreshAllStaticData(); err != nil {
		return fmt.Errorf("failed to refresh static data: %v", err)
	}
	
	s.lastStaticUpdate = time.Now()
	log.Println("Forced static data refresh completed")
	return nil
}

// GetStaticDataInfo returns information about static data cache
func (s *DataService) GetStaticDataInfo() map[string]interface{} {
	s.staticDataMux.RLock()
	defer s.staticDataMux.RUnlock()
	
	return map[string]interface{}{
		"last_update":    s.lastStaticUpdate,
		"hours_since_update": time.Since(s.lastStaticUpdate).Hours(),
		"next_update":    s.lastStaticUpdate.Add(24 * time.Hour),
	}
}

// WebSocket Interface Implementation for DataServiceInterface
// These methods wrap existing functionality for WebSocket usage

// WSGetMatches returns all matches (interface implementation)
func (s *DataService) WSGetMatches() (interface{}, error) {
	matches := s.GetMatches()
	return matches, nil
}

// WSGetLiveMatches returns live matches (interface implementation)
func (s *DataService) WSGetLiveMatches() (interface{}, error) {
	matches := s.GetLiveMatches()
	return matches, nil
}

// WSGetMatchDetails returns match details (interface implementation)
func (s *DataService) WSGetMatchDetails(matchID string) (interface{}, error) {
	match, err := s.GetMatch(matchID)
	if err != nil {
		return nil, err
	}
	return match, nil
}

// WSGetScorecard returns match scorecard (interface implementation)
func (s *DataService) WSGetScorecard(matchID string) (interface{}, error) {
	scorecard, err := s.GetScorecard(matchID)
	if err != nil {
		return nil, err
	}
	return scorecard, nil
}

// WSGetCommentary returns match commentary (interface implementation)
func (s *DataService) WSGetCommentary(matchID string) (interface{}, error) {
	commentary, err := s.GetCommentary(matchID)
	if err != nil {
		return nil, err
	}
	return commentary, nil
}

// WSGetLiveMatchData returns live match data (interface implementation)
func (s *DataService) WSGetLiveMatchData(matchID string) (interface{}, error) {
	liveData, err := s.GetLiveMatchData(matchID)
	if err != nil {
		return nil, err
	}
	return liveData, nil
}

// WSGetTournaments returns tournaments (interface implementation)
func (s *DataService) WSGetTournaments() (interface{}, error) {
	tournaments := s.GetTournaments()
	return tournaments, nil
}

// WSGetSeries returns series (interface implementation)
func (s *DataService) WSGetSeries() (interface{}, error) {
	series := s.GetSeries()
	return series, nil
}

// WSGetTeams returns teams (interface implementation)
func (s *DataService) WSGetTeams() (interface{}, error) {
	teams := s.GetTeams()
	return teams, nil
}

// WSGetTeamDetails returns team details (interface implementation)
func (s *DataService) WSGetTeamDetails(teamID string) (interface{}, error) {
	team, err := s.GetTeam(teamID)
	if err != nil {
		return nil, err
	}
	return team, nil
}

// WSGetPlayerDetails returns player details (interface implementation)
func (s *DataService) WSGetPlayerDetails(playerID string) (interface{}, error) {
	player, err := s.GetPlayer(playerID)
	if err != nil {
		return nil, err
	}
	return player, nil
}

// WSGetRankings returns rankings (interface implementation)
func (s *DataService) WSGetRankings() (interface{}, error) {
	rankings, err := s.GetRankings("teams", "test")
	if err != nil {
		return nil, err
	}
	return rankings, nil
}

// WSGetPlayerStats returns player statistics (interface implementation)
func (s *DataService) WSGetPlayerStats() (interface{}, error) {
	// Return basic stats info since we don't have a specific player ID
	return map[string]interface{}{
		"message": "Player stats available via GetPlayerDetails with player_id",
		"note":    "Use get_player_details operation with specific player_id for detailed player stats",
	}, nil
}

// WSGetStats returns general statistics (interface implementation)
func (s *DataService) WSGetStats() (interface{}, error) {
	allMatches := s.GetMatches()
	liveMatches := s.GetLiveMatches()
	tournaments := s.GetTournaments()
	series := s.GetSeries()
	teams := s.GetTeams()
	
	stats := map[string]interface{}{
		"total_matches":     len(allMatches),
		"live_matches":      len(liveMatches),
		"tournaments":       len(tournaments),
		"series":           len(series),
		"teams":            len(teams),
		"static_data":      s.GetStaticDataInfo(),
	}
	return stats, nil
}

// WSSubscribeToMatch subscribes client to match updates (interface implementation)
func (s *DataService) WSSubscribeToMatch(matchID, clientID string) (interface{}, error) {
	err := s.SubscribeToMatch(clientID, matchID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"client_id": clientID,
		"match_id":  matchID,
		"message":   "Successfully subscribed to match updates",
	}, nil
}

// WSUnsubscribeFromMatch unsubscribes client from match updates (interface implementation)
func (s *DataService) WSUnsubscribeFromMatch(matchID, clientID string) (interface{}, error) {
	s.UnsubscribeFromMatch(clientID, matchID)
	return map[string]interface{}{
		"client_id": clientID,
		"match_id":  matchID,
		"message":   "Successfully unsubscribed from match updates",
	}, nil
}

// WSGetMatchSubscribers returns match subscribers (interface implementation)
func (s *DataService) WSGetMatchSubscribers(matchID string) (interface{}, error) {
	subscribers := s.GetMatchSubscribers(matchID)
	return map[string]interface{}{
		"match_id":    matchID,
		"subscribers": subscribers,
		"count":       len(subscribers),
	}, nil
}

// WSForceMatchUpdate forces match data update (interface implementation)
func (s *DataService) WSForceMatchUpdate(matchID string) (interface{}, error) {
	err := s.ForceRefresh(matchID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"match_id": matchID,
		"message":  "Match data updated successfully",
	}, nil
}

// WSRefreshStaticData refreshes static data (interface implementation)
func (s *DataService) WSRefreshStaticData() (interface{}, error) {
	err := s.ForceRefreshStaticData()
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"message":     "Static data refreshed successfully",
		"static_data": s.GetStaticDataInfo(),
	}, nil
}

// populateStaticDataIfEmpty populates static data from API if empty in GCS
func (s *DataService) populateStaticDataIfEmpty() error {
	log.Println("Checking if static data needs population...")
	
	// Check if static store is available
	if s.staticStore == nil {
		log.Println("Static store not available, skipping static data population")
		return nil
	}
	
	// Check if static data exists, if not populate from API
	tournaments := s.staticStore.GetTournaments()
	if len(tournaments) == 0 {
		log.Println("Static data appears empty, populating from API...")
		
		// Fetch and populate tournaments
		if err := s.populateTournaments(); err != nil {
			log.Printf("Error populating tournaments: %v", err)
		}
		
		// Fetch and populate teams  
		if err := s.populateTeams(); err != nil {
			log.Printf("Error populating teams: %v", err)
		}
		
		// Fetch and populate players
		if err := s.populatePlayers(); err != nil {
			log.Printf("Error populating players: %v", err)
		}
		
		// Fetch and populate rankings
		if err := s.populateRankings(); err != nil {
			log.Printf("Error populating rankings: %v", err)
		}
		
		log.Println("Static data population completed")
		return nil
	}
	
	log.Println("Static data already exists, skipping population")
	return nil
}

// populateTournaments fetches tournaments from API and stores them
func (s *DataService) populateTournaments() error {
	// Check if static store is available
	if s.staticStore == nil {
		log.Println("Static store not available, skipping tournament population")
		return nil
	}
	
	// Use the existing API client method to get series (which includes tournaments)
	series, err := s.apiClient.GetInternationalSeries()
	if err != nil {
		return fmt.Errorf("failed to fetch series: %w", err)
	}
	
	// Convert series to tournaments format
	tournaments := make([]*models.Tournament, 0, len(series))
	for _, ser := range series {
		tournament := &models.Tournament{
			ID:          ser.ID,
			Name:        ser.Name,
			ShortName:   ser.Name, // Use name as short name since ShortName doesn't exist
			StartDate:   ser.StartDate,
			EndDate:     ser.EndDate,
			Status:      "active", // Default status since not available in Series
			MatchType:   "international", // Default match type
			Category:    "international", // Default category
		}
		tournaments = append(tournaments, tournament)
	}
	
	s.staticStore.UpdateTournaments(tournaments)
	log.Printf("Populated %d tournaments", len(tournaments))
	return nil
}

// populateTeams fetches teams from API and stores them  
func (s *DataService) populateTeams() error {
	// Check if static store is available
	if s.staticStore == nil {
		log.Println("Static store not available, skipping team population")
		return nil
	}
	
	// Use the existing API client method to get teams
	teams, err := s.apiClient.GetInternationalTeams()
	if err != nil {
		return fmt.Errorf("failed to fetch teams: %w", err)
	}
	
	// Store teams individually 
	for _, team := range teams {
		s.staticStore.UpdateTeam(&team)
	}
	
	log.Printf("Populated %d teams", len(teams))
	return nil
}

// populatePlayers fetches player data and stores it
func (s *DataService) populatePlayers() error {
	// For now, we'll just log that players would be populated
	// The actual player data fetching would require additional API endpoints
	// that aren't currently implemented in the APIClient
	log.Println("Player population not implemented yet - would require additional API endpoints")
	return nil
}

// populateRankings fetches ranking data and stores it
func (s *DataService) populateRankings() error {
	// Check if static store is available
	if s.staticStore == nil {
		log.Println("Static store not available, skipping rankings population")
		return nil
	}
	
	// Fetch different format rankings
	formats := []string{"test", "odi", "t20"}
	
	for _, format := range formats {
		rankings, err := s.apiClient.GetPlayerRankings(format)
		if err != nil {
			log.Printf("Failed to fetch %s player rankings: %v", format, err)
			continue
		}
		
		if rankings != nil {
			s.staticStore.UpdateRankings(rankings)
			log.Printf("Updated %s player rankings", format)
		}
	}
	
	// Fetch team rankings
	matchTypes := []int{1, 2, 3} // Test, ODI, T20
	for _, matchType := range matchTypes {
		rankings, err := s.apiClient.GetTeamRankings(matchType)
		if err != nil {
			log.Printf("Failed to fetch team rankings for match type %d: %v", matchType, err)
			continue
		}
		
		if rankings != nil {
			s.staticStore.UpdateRankings(rankings)
			log.Printf("Updated team rankings for match type %d", matchType)
		}
	}
	
	log.Println("Completed rankings population")
	return nil
}




