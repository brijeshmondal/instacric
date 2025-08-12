package cache

import (
	"encoding/json"
	"fmt"
	"log"

	"instacric-backend/internal/models"
	"instacric-backend/internal/storage"
)

// CacheService provides caching functionality for cricket data
type CacheService struct {
	gcsStorage *storage.GCSStorage
	enabled    bool
}

// NewCacheService creates a new cache service
func NewCacheService(bucketName, credentialsPath string) (*CacheService, error) {
	if bucketName == "" {
		log.Println("GCS bucket name not provided, caching disabled")
		return &CacheService{enabled: false}, nil
	}

	gcsStorage, err := storage.NewGCSStorage(bucketName, credentialsPath)
	if err != nil {
		log.Printf("Failed to initialize GCS storage: %v, caching disabled", err)
		return &CacheService{enabled: false}, nil
	}

	return &CacheService{
		gcsStorage: gcsStorage,
		enabled:    true,
	}, nil
}

// IsEnabled returns whether caching is enabled
func (cs *CacheService) IsEnabled() bool {
	return cs.enabled
}

// Player Stats Caching (7 days expiry)
func (cs *CacheService) GetPlayerStats(playerID string) (*models.PlayerStats, bool) {
	if !cs.enabled {
		return nil, false
	}

	data, found, err := cs.gcsStorage.GetData("player-stats", playerID)
	if err != nil {
		log.Printf("Error getting player stats from cache: %v", err)
		return nil, false
	}

	if !found {
		return nil, false
	}

	// Convert interface{} back to PlayerStats
	if statsMap, ok := data.(map[string]interface{}); ok {
		stats := &models.PlayerStats{}
		if err := cs.mapToStruct(statsMap, stats); err != nil {
			log.Printf("Error converting cached player stats: %v", err)
			return nil, false
		}
		return stats, true
	}

	return nil, false
}

func (cs *CacheService) StorePlayerStats(playerID string, stats *models.PlayerStats) {
	if !cs.enabled || stats == nil {
		return
	}

	if err := cs.gcsStorage.StoreData("player-stats", playerID, stats); err != nil {
		log.Printf("Error storing player stats in cache: %v", err)
	}
}

// Team Rankings Caching (30 days expiry)
func (cs *CacheService) GetRankings(category, format string) (*models.Rankings, bool) {
	if !cs.enabled {
		return nil, false
	}

	key := fmt.Sprintf("%s-%s", category, format)
	data, found, err := cs.gcsStorage.GetData("rankings", key)
	if err != nil {
		log.Printf("Error getting rankings from cache: %v", err)
		return nil, false
	}

	if !found {
		return nil, false
	}

	if rankingsMap, ok := data.(map[string]interface{}); ok {
		rankings := &models.Rankings{}
		if err := cs.mapToStruct(rankingsMap, rankings); err != nil {
			log.Printf("Error converting cached rankings: %v", err)
			return nil, false
		}
		return rankings, true
	}

	return nil, false
}

func (cs *CacheService) StoreRankings(category, format string, rankings *models.Rankings) {
	if !cs.enabled || rankings == nil {
		return
	}

	key := fmt.Sprintf("%s-%s", category, format)
	if err := cs.gcsStorage.StoreData("rankings", key, rankings); err != nil {
		log.Printf("Error storing rankings in cache: %v", err)
	}
}

// Tournament Schedule Caching (14 days expiry)
func (cs *CacheService) GetTournaments() ([]*models.Tournament, bool) {
	if !cs.enabled {
		return nil, false
	}

	data, found, err := cs.gcsStorage.GetData("tournament-data", "all-tournaments")
	if err != nil {
		log.Printf("Error getting tournaments from cache: %v", err)
		return nil, false
	}

	if !found {
		return nil, false
	}

	if tournamentsData, ok := data.([]interface{}); ok {
		var tournaments []*models.Tournament
		for _, item := range tournamentsData {
			if tournamentMap, ok := item.(map[string]interface{}); ok {
				tournament := &models.Tournament{}
				if err := cs.mapToStruct(tournamentMap, tournament); err != nil {
					log.Printf("Error converting cached tournament: %v", err)
					continue
				}
				tournaments = append(tournaments, tournament)
			}
		}
		return tournaments, true
	}

	return nil, false
}

func (cs *CacheService) StoreTournaments(tournaments []*models.Tournament) {
	if !cs.enabled || len(tournaments) == 0 {
		return
	}

	if err := cs.gcsStorage.StoreData("tournament-data", "all-tournaments", tournaments); err != nil {
		log.Printf("Error storing tournaments in cache: %v", err)
	}
}

// Series Data Caching (14 days expiry)
func (cs *CacheService) GetSeries() ([]*models.Series, bool) {
	if !cs.enabled {
		return nil, false
	}

	data, found, err := cs.gcsStorage.GetData("schedule", "all-series")
	if err != nil {
		log.Printf("Error getting series from cache: %v", err)
		return nil, false
	}

	if !found {
		return nil, false
	}

	if seriesData, ok := data.([]interface{}); ok {
		var series []*models.Series
		for _, item := range seriesData {
			if seriesMap, ok := item.(map[string]interface{}); ok {
				s := &models.Series{}
				if err := cs.mapToStruct(seriesMap, s); err != nil {
					log.Printf("Error converting cached series: %v", err)
					continue
				}
				series = append(series, s)
			}
		}
		return series, true
	}

	return nil, false
}

func (cs *CacheService) StoreSeries(series []*models.Series) {
	if !cs.enabled || len(series) == 0 {
		return
	}

	if err := cs.gcsStorage.StoreData("schedule", "all-series", series); err != nil {
		log.Printf("Error storing series in cache: %v", err)
	}
}

// Team Info Caching (90 days expiry)
func (cs *CacheService) GetTeams() ([]*models.Team, bool) {
	if !cs.enabled {
		return nil, false
	}

	data, found, err := cs.gcsStorage.GetData("team-info", "all-teams")
	if err != nil {
		log.Printf("Error getting teams from cache: %v", err)
		return nil, false
	}

	if !found {
		return nil, false
	}

	if teamsData, ok := data.([]interface{}); ok {
		var teams []*models.Team
		for _, item := range teamsData {
			if teamMap, ok := item.(map[string]interface{}); ok {
				team := &models.Team{}
				if err := cs.mapToStruct(teamMap, team); err != nil {
					log.Printf("Error converting cached team: %v", err)
					continue
				}
				teams = append(teams, team)
			}
		}
		return teams, true
	}

	return nil, false
}

func (cs *CacheService) StoreTeams(teams []*models.Team) {
	if !cs.enabled || len(teams) == 0 {
		return
	}

	if err := cs.gcsStorage.StoreData("team-info", "all-teams", teams); err != nil {
		log.Printf("Error storing teams in cache: %v", err)
	}
}

// Individual Team Caching (90 days expiry)
func (cs *CacheService) GetTeam(teamID string) (*models.Team, bool) {
	if !cs.enabled {
		return nil, false
	}

	data, found, err := cs.gcsStorage.GetData("team-info", teamID)
	if err != nil {
		log.Printf("Error getting team from cache: %v", err)
		return nil, false
	}

	if !found {
		return nil, false
	}

	if teamMap, ok := data.(map[string]interface{}); ok {
		team := &models.Team{}
		if err := cs.mapToStruct(teamMap, team); err != nil {
			log.Printf("Error converting cached team: %v", err)
			return nil, false
		}
		return team, true
	}

	return nil, false
}

func (cs *CacheService) StoreTeam(teamID string, team *models.Team) {
	if !cs.enabled || team == nil {
		return
	}

	if err := cs.gcsStorage.StoreData("team-info", teamID, team); err != nil {
		log.Printf("Error storing team in cache: %v", err)
	}
}

// Player Profile Caching (60 days expiry)
func (cs *CacheService) GetPlayer(playerID string) (*models.Player, bool) {
	if !cs.enabled {
		return nil, false
	}

	data, found, err := cs.gcsStorage.GetData("player-profiles", playerID)
	if err != nil {
		log.Printf("Error getting player from cache: %v", err)
		return nil, false
	}

	if !found {
		return nil, false
	}

	if playerMap, ok := data.(map[string]interface{}); ok {
		player := &models.Player{}
		if err := cs.mapToStruct(playerMap, player); err != nil {
			log.Printf("Error converting cached player: %v", err)
			return nil, false
		}
		return player, true
	}

	return nil, false
}

func (cs *CacheService) StorePlayer(playerID string, player *models.Player) {
	if !cs.enabled || player == nil {
		return
	}

	if err := cs.gcsStorage.StoreData("player-profiles", playerID, player); err != nil {
		log.Printf("Error storing player in cache: %v", err)
	}
}

// Cache Management Methods
func (cs *CacheService) InvalidatePlayerStats(playerID string) {
	if !cs.enabled {
		return
	}

	if err := cs.gcsStorage.DeleteData("player-stats", playerID); err != nil {
		log.Printf("Error invalidating player stats cache: %v", err)
	}
}

func (cs *CacheService) InvalidateRankings(category, format string) {
	if !cs.enabled {
		return
	}

	key := fmt.Sprintf("%s-%s", category, format)
	if err := cs.gcsStorage.DeleteData("rankings", key); err != nil {
		log.Printf("Error invalidating rankings cache: %v", err)
	}
}

func (cs *CacheService) ClearExpiredCache() {
	if !cs.enabled {
		return
	}

	if err := cs.gcsStorage.ClearExpiredCache(); err != nil {
		log.Printf("Error clearing expired cache: %v", err)
	}
}

func (cs *CacheService) GetCacheStats() map[string]interface{} {
	if !cs.enabled {
		return map[string]interface{}{
			"enabled": false,
			"message": "Caching is disabled",
		}
	}

	stats, err := cs.gcsStorage.GetCacheStats()
	if err != nil {
		log.Printf("Error getting cache stats: %v", err)
		return map[string]interface{}{
			"error": fmt.Sprintf("Failed to get cache stats: %v", err),
		}
	}

	stats["enabled"] = true
	stats["bucket"] = cs.gcsStorage
	return stats
}

// Close closes the cache service
func (cs *CacheService) Close() error {
	if !cs.enabled {
		return nil
	}
	return cs.gcsStorage.Close()
}

// Helper method to convert map to struct (simple implementation)
func (cs *CacheService) mapToStruct(data map[string]interface{}, result interface{}) error {
	// This is a simplified conversion. In production, you might want to use
	// a more robust library like mapstructure or implement proper JSON marshaling
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return json.Unmarshal(jsonData, result)
}
