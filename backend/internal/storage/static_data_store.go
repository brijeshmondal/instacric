package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"

	"instacric-backend/internal/models"
)

// StaticDataStore handles Google Cloud Storage for static cricket data
type StaticDataStore struct {
	client     *storage.Client
	bucketName string
	ctx        context.Context
	
	// In-memory static data
	mu              sync.RWMutex
	playerProfiles  map[string]*models.Player      // player_id -> Player
	teamProfiles    map[string]*models.Team        // team_id -> Team
	tournaments     []*models.Tournament
	series          []*models.Series
	rankings        *models.Rankings
	playerStats     map[string]*models.PlayerStats // player_id -> PlayerStats
	
	// Metadata
	lastLoaded      time.Time
	lastFlushed     time.Time
	flushInterval   time.Duration
	
	// Flush timer
	flushTimer      *time.Timer
}

// StaticDataMetadata tracks when data was last updated
type StaticDataMetadata struct {
	LastUpdated     time.Time `json:"last_updated"`
	DataVersion     string    `json:"data_version"`
	ExpiresAt       time.Time `json:"expires_at"`
	Description     string    `json:"description"`
}

// StaticDataBundle contains all static data for storage
type StaticDataBundle struct {
	PlayerProfiles  map[string]*models.Player      `json:"player_profiles"`
	TeamProfiles    map[string]*models.Team        `json:"team_profiles"`
	Tournaments     []*models.Tournament           `json:"tournaments"`
	Series          []*models.Series               `json:"series"`
	Rankings        *models.Rankings               `json:"rankings"`
	PlayerStats     map[string]*models.PlayerStats `json:"player_stats"`
	Metadata        StaticDataMetadata             `json:"metadata"`
}

// NewStaticDataStore creates a new static data store with GCS backend
func NewStaticDataStore(bucketName string, credentialsPath string) (*StaticDataStore, error) {
	ctx := context.Background()
	
	var client *storage.Client
	var err error
	
	if credentialsPath != "" {
		client, err = storage.NewClient(ctx, option.WithCredentialsFile(credentialsPath))
	} else {
		// Use Application Default Credentials
		client, err = storage.NewClient(ctx)
	}
	
	if err != nil {
		return nil, fmt.Errorf("failed to create GCS client: %v", err)
	}

	store := &StaticDataStore{
		client:        client,
		bucketName:    bucketName,
		ctx:           ctx,
		flushInterval: 20 * time.Hour, // Flush every 20 hours
		
		// Initialize in-memory data structures
		playerProfiles: make(map[string]*models.Player),
		teamProfiles:   make(map[string]*models.Team),
		tournaments:    make([]*models.Tournament, 0),
		series:         make([]*models.Series, 0),
		playerStats:    make(map[string]*models.PlayerStats),
	}

	// Verify bucket exists
	if err := store.verifyBucket(); err != nil {
		return nil, fmt.Errorf("bucket verification failed: %v", err)
	}

	log.Printf("Static Data Store initialized with bucket: %s", bucketName)
	return store, nil
}

// verifyBucket checks if the bucket exists and is accessible
func (s *StaticDataStore) verifyBucket() error {
	bucket := s.client.Bucket(s.bucketName)
	_, err := bucket.Attrs(s.ctx)
	if err != nil {
		return fmt.Errorf("unable to access bucket %s: %v", s.bucketName, err)
	}
	return nil
}

// LoadStaticDataOnStartup loads all static data from GCS on application startup
func (s *StaticDataStore) LoadStaticDataOnStartup() error {
	log.Println("Loading static data from Google Cloud Storage on startup...")
	
	// Try to load existing data from GCS
	if err := s.loadFromGCS(); err != nil {
		log.Printf("Warning: Could not load static data from GCS: %v", err)
		log.Println("Starting with empty static data - will be populated on first API calls")
		s.initializeEmptyData()
	}
	
	// Start the flush timer
	s.startFlushTimer()
	
	log.Printf("Static data loaded successfully. Last loaded: %v", s.lastLoaded)
	return nil
}

// loadFromGCS loads static data bundle from Google Cloud Storage
func (s *StaticDataStore) loadFromGCS() error {
	objectName := "static-data/cricket-static-data.json"
	
	obj := s.client.Bucket(s.bucketName).Object(objectName)
	reader, err := obj.NewReader(s.ctx)
	if err != nil {
		return fmt.Errorf("failed to read object %s: %v", objectName, err)
	}
	defer reader.Close()

	var bundle StaticDataBundle
	decoder := json.NewDecoder(reader)
	if err := decoder.Decode(&bundle); err != nil {
		return fmt.Errorf("failed to decode static data bundle: %v", err)
	}

	// Load data into memory with write lock
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.playerProfiles = bundle.PlayerProfiles
	s.teamProfiles = bundle.TeamProfiles
	s.tournaments = bundle.Tournaments
	s.series = bundle.Series
	s.rankings = bundle.Rankings
	s.playerStats = bundle.PlayerStats
	s.lastLoaded = time.Now()
	
	// Check if data is still valid (not expired)
	if time.Now().After(bundle.Metadata.ExpiresAt) {
		log.Printf("Warning: Static data has expired (expired at: %v)", bundle.Metadata.ExpiresAt)
	}
	
	log.Printf("Loaded static data bundle: %d players, %d teams, %d tournaments, %d series",
		len(s.playerProfiles), len(s.teamProfiles), len(s.tournaments), len(s.series))
	
	return nil
}

// initializeEmptyData initializes empty data structures
func (s *StaticDataStore) initializeEmptyData() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.playerProfiles = make(map[string]*models.Player)
	s.teamProfiles = make(map[string]*models.Team)
	s.tournaments = make([]*models.Tournament, 0)
	s.series = make([]*models.Series, 0)
	s.playerStats = make(map[string]*models.PlayerStats)
	s.rankings = nil
	s.lastLoaded = time.Now()
}

// startFlushTimer starts the timer to flush data every 20 hours
func (s *StaticDataStore) startFlushTimer() {
	if s.flushTimer != nil {
		s.flushTimer.Stop()
	}
	
	s.flushTimer = time.AfterFunc(s.flushInterval, func() {
		if err := s.FlushToGCS(); err != nil {
			log.Printf("Error flushing static data to GCS: %v", err)
		}
		// Restart the timer for next flush
		s.startFlushTimer()
	})
	
	log.Printf("Static data flush timer started - will flush every %v", s.flushInterval)
}

// FlushToGCS saves current in-memory static data to Google Cloud Storage
func (s *StaticDataStore) FlushToGCS() error {
	log.Println("Flushing static data to Google Cloud Storage...")
	
	s.mu.RLock()
	
	// Create metadata
	metadata := StaticDataMetadata{
		LastUpdated: time.Now(),
		DataVersion: fmt.Sprintf("v%d", time.Now().Unix()),
		ExpiresAt:   time.Now().Add(30 * 24 * time.Hour), // Data expires in 30 days
		Description: "Cricket static data bundle - players, teams, tournaments, rankings",
	}
	
	// Create bundle
	bundle := StaticDataBundle{
		PlayerProfiles: s.playerProfiles,
		TeamProfiles:   s.teamProfiles,
		Tournaments:    s.tournaments,
		Series:         s.series,
		Rankings:       s.rankings,
		PlayerStats:    s.playerStats,
		Metadata:       metadata,
	}
	
	s.mu.RUnlock()
	
	// Marshal to JSON
	data, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal static data bundle: %v", err)
	}
	
	// Upload to GCS
	objectName := "static-data/cricket-static-data.json"
	obj := s.client.Bucket(s.bucketName).Object(objectName)
	
	writer := obj.NewWriter(s.ctx)
	writer.ContentType = "application/json"
	
	// Set metadata
	writer.Metadata = map[string]string{
		"data-type":     "cricket-static-data",
		"last-updated":  metadata.LastUpdated.Format(time.RFC3339),
		"data-version":  metadata.DataVersion,
		"expires-at":    metadata.ExpiresAt.Format(time.RFC3339),
	}
	
	if _, err := writer.Write(data); err != nil {
		writer.Close()
		return fmt.Errorf("failed to write data to GCS: %v", err)
	}
	
	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to close GCS writer: %v", err)
	}
	
	s.lastFlushed = time.Now()
	log.Printf("Static data flushed to GCS successfully. Object: %s, Size: %d bytes", objectName, len(data))
	
	return nil
}

// Shutdown gracefully shuts down the static data store
func (s *StaticDataStore) Shutdown() error {
	log.Println("Shutting down Static Data Store...")
	
	// Stop flush timer
	if s.flushTimer != nil {
		s.flushTimer.Stop()
	}
	
	// Final flush to GCS
	if err := s.FlushToGCS(); err != nil {
		log.Printf("Error during final flush: %v", err)
	}
	
	// Close GCS client
	if err := s.client.Close(); err != nil {
		return fmt.Errorf("failed to close GCS client: %v", err)
	}
	
	log.Println("Static Data Store shutdown complete")
	return nil
}

// ===== READ METHODS =====

// GetPlayer returns a player profile from in-memory data
func (s *StaticDataStore) GetPlayer(playerID string) (*models.Player, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	player, exists := s.playerProfiles[playerID]
	return player, exists
}

// GetTeam returns a team profile from in-memory data
func (s *StaticDataStore) GetTeam(teamID string) (*models.Team, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	team, exists := s.teamProfiles[teamID]
	return team, exists
}

// GetTournaments returns all tournaments from in-memory data
func (s *StaticDataStore) GetTournaments() []*models.Tournament {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	// Return a copy to prevent external modification
	result := make([]*models.Tournament, len(s.tournaments))
	copy(result, s.tournaments)
	return result
}

// GetSeries returns all series from in-memory data
func (s *StaticDataStore) GetSeries() []*models.Series {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	// Return a copy to prevent external modification
	result := make([]*models.Series, len(s.series))
	copy(result, s.series)
	return result
}

// GetRankings returns current rankings from in-memory data
func (s *StaticDataStore) GetRankings() *models.Rankings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	return s.rankings
}

// GetTeams returns all teams from in-memory data as a slice
func (s *StaticDataStore) GetTeams() []*models.Team {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	teams := make([]*models.Team, 0, len(s.teamProfiles))
	for _, team := range s.teamProfiles {
		teams = append(teams, team)
	}
	return teams
}

// GetPlayers returns all players from in-memory data as a slice
func (s *StaticDataStore) GetPlayers() []*models.Player {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	players := make([]*models.Player, 0, len(s.playerProfiles))
	for _, player := range s.playerProfiles {
		players = append(players, player)
	}
	return players
}

// GetPlayerStats returns player statistics from in-memory data
func (s *StaticDataStore) GetPlayerStats(playerID string) (*models.PlayerStats, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	stats, exists := s.playerStats[playerID]
	return stats, exists
}

// ===== UPDATE METHODS =====

// UpdatePlayer updates or adds a player profile in memory
func (s *StaticDataStore) UpdatePlayer(player *models.Player) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.playerProfiles[player.ID] = player
	log.Printf("Updated player profile for: %s (%s)", player.Name, player.ID)
}

// UpdateTeam updates or adds a team profile in memory
func (s *StaticDataStore) UpdateTeam(team *models.Team) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.teamProfiles[team.ID] = team
	log.Printf("Updated team profile for: %s (%s)", team.Name, team.ID)
}

// UpdateTournaments replaces all tournaments in memory
func (s *StaticDataStore) UpdateTournaments(tournaments []*models.Tournament) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.tournaments = tournaments
	log.Printf("Updated tournaments data: %d tournaments", len(tournaments))
}

// UpdateSeries replaces all series in memory
func (s *StaticDataStore) UpdateSeries(series []*models.Series) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.series = series
	log.Printf("Updated series data: %d series", len(series))
}

// UpdateRankings updates rankings in memory
func (s *StaticDataStore) UpdateRankings(rankings *models.Rankings) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.rankings = rankings
	log.Println("Updated rankings data")
}

// UpdatePlayerStats updates or adds player statistics in memory
func (s *StaticDataStore) UpdatePlayerStats(playerID string, stats *models.PlayerStats) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.playerStats[playerID] = stats
	log.Printf("Updated player stats for: %s", playerID)
}

// ===== STATUS METHODS =====

// GetStatus returns the current status of the static data store
func (s *StaticDataStore) GetStatus() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	return map[string]interface{}{
		"bucket_name":      s.bucketName,
		"last_loaded":      s.lastLoaded,
		"last_flushed":     s.lastFlushed,
		"flush_interval":   s.flushInterval.String(),
		"players_count":    len(s.playerProfiles),
		"teams_count":      len(s.teamProfiles),
		"tournaments":      len(s.tournaments),
		"series":           len(s.series),
		"has_rankings":     s.rankings != nil,
		"player_stats":     len(s.playerStats),
		"next_flush_in":    time.Until(s.lastFlushed.Add(s.flushInterval)).String(),
	}
}
