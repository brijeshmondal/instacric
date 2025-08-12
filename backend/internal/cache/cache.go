package cache

import (
	"sync"
	"time"

	"instacric-backend/internal/models"
)

// DataCache represents an in-memory cache for cricket data
type DataCache struct {
	// Matches data
	matches      map[string]*models.Match
	liveMatches  map[string]*models.Match
	matchesMux   sync.RWMutex

	// Scorecard data
	scorecards   map[string]*models.Scorecard
	scorecardMux sync.RWMutex

	// Commentary data
	commentary   map[string]*models.Commentary
	commentaryMux sync.RWMutex

	// Tournament and series data
	tournaments  map[string]*models.Tournament
	series       map[string]*models.Series
	tournamentMux sync.RWMutex

	// Team and player data
	teams        map[string]*models.Team
	players      map[string]*models.Player
	playerStats  map[string]*models.PlayerStats
	teamMux      sync.RWMutex

	// Rankings data
	rankings     map[string]*models.Rankings
	rankingsMux  sync.RWMutex

	// Cache metadata
	lastUpdated  map[string]time.Time
	metaMux      sync.RWMutex
}

// NewDataCache creates a new instance of DataCache
func NewDataCache() *DataCache {
	return &DataCache{
		matches:     make(map[string]*models.Match),
		liveMatches: make(map[string]*models.Match),
		scorecards:  make(map[string]*models.Scorecard),
		commentary:  make(map[string]*models.Commentary),
		tournaments: make(map[string]*models.Tournament),
		series:      make(map[string]*models.Series),
		teams:       make(map[string]*models.Team),
		players:     make(map[string]*models.Player),
		playerStats: make(map[string]*models.PlayerStats),
		rankings:    make(map[string]*models.Rankings),
		lastUpdated: make(map[string]time.Time),
	}
}

// Match operations
func (c *DataCache) SetMatch(match *models.Match) {
	c.matchesMux.Lock()
	defer c.matchesMux.Unlock()
	
	c.matches[match.ID] = match
	if match.Live {
		c.liveMatches[match.ID] = match
	}
	
	c.setLastUpdated("matches")
}

func (c *DataCache) GetMatch(id string) (*models.Match, bool) {
	c.matchesMux.RLock()
	defer c.matchesMux.RUnlock()
	
	match, exists := c.matches[id]
	return match, exists
}

func (c *DataCache) GetAllMatches() []*models.Match {
	c.matchesMux.RLock()
	defer c.matchesMux.RUnlock()
	
	matches := make([]*models.Match, 0, len(c.matches))
	for _, match := range c.matches {
		matches = append(matches, match)
	}
	return matches
}

func (c *DataCache) GetLiveMatches() []*models.Match {
	c.matchesMux.RLock()
	defer c.matchesMux.RUnlock()
	
	matches := make([]*models.Match, 0, len(c.liveMatches))
	for _, match := range c.liveMatches {
		matches = append(matches, match)
	}
	return matches
}

func (c *DataCache) SetMatches(matches []*models.Match) {
	c.matchesMux.Lock()
	defer c.matchesMux.Unlock()
	
	// Clear existing matches
	c.matches = make(map[string]*models.Match)
	c.liveMatches = make(map[string]*models.Match)
	
	// Add new matches
	for _, match := range matches {
		c.matches[match.ID] = match
		if match.Live {
			c.liveMatches[match.ID] = match
		}
	}
	
	c.setLastUpdated("matches")
}

// Scorecard operations
func (c *DataCache) SetScorecard(scorecard *models.Scorecard) {
	c.scorecardMux.Lock()
	defer c.scorecardMux.Unlock()
	
	c.scorecards[scorecard.MatchID] = scorecard
	c.setLastUpdated("scorecard_" + scorecard.MatchID)
}

func (c *DataCache) GetScorecard(matchID string) (*models.Scorecard, bool) {
	c.scorecardMux.RLock()
	defer c.scorecardMux.RUnlock()
	
	scorecard, exists := c.scorecards[matchID]
	return scorecard, exists
}

// Commentary operations
func (c *DataCache) SetCommentary(commentary *models.Commentary) {
	c.commentaryMux.Lock()
	defer c.commentaryMux.Unlock()
	
	c.commentary[commentary.MatchID] = commentary
	c.setLastUpdated("commentary_" + commentary.MatchID)
}

func (c *DataCache) GetCommentary(matchID string) (*models.Commentary, bool) {
	c.commentaryMux.RLock()
	defer c.commentaryMux.RUnlock()
	
	commentary, exists := c.commentary[matchID]
	return commentary, exists
}

// Tournament operations
func (c *DataCache) SetTournaments(tournaments []*models.Tournament) {
	c.tournamentMux.Lock()
	defer c.tournamentMux.Unlock()
	
	c.tournaments = make(map[string]*models.Tournament)
	for _, tournament := range tournaments {
		c.tournaments[tournament.ID] = tournament
	}
	
	c.setLastUpdated("tournaments")
}

func (c *DataCache) GetAllTournaments() []*models.Tournament {
	c.tournamentMux.RLock()
	defer c.tournamentMux.RUnlock()
	
	tournaments := make([]*models.Tournament, 0, len(c.tournaments))
	for _, tournament := range c.tournaments {
		tournaments = append(tournaments, tournament)
	}
	return tournaments
}

// Series operations
func (c *DataCache) SetSeries(seriesList []*models.Series) {
	c.tournamentMux.Lock()
	defer c.tournamentMux.Unlock()
	
	c.series = make(map[string]*models.Series)
	for _, series := range seriesList {
		c.series[series.ID] = series
	}
	
	c.setLastUpdated("series")
}

func (c *DataCache) GetAllSeries() []*models.Series {
	c.tournamentMux.RLock()
	defer c.tournamentMux.RUnlock()
	
	series := make([]*models.Series, 0, len(c.series))
	for _, s := range c.series {
		series = append(series, s)
	}
	return series
}

// Team operations
func (c *DataCache) SetTeams(teams []*models.Team) {
	c.teamMux.Lock()
	defer c.teamMux.Unlock()
	
	c.teams = make(map[string]*models.Team)
	for _, team := range teams {
		c.teams[team.ID] = team
	}
	
	c.setLastUpdated("teams")
}

func (c *DataCache) GetTeam(id string) (*models.Team, bool) {
	c.teamMux.RLock()
	defer c.teamMux.RUnlock()
	
	team, exists := c.teams[id]
	return team, exists
}

func (c *DataCache) GetAllTeams() []*models.Team {
	c.teamMux.RLock()
	defer c.teamMux.RUnlock()
	
	teams := make([]*models.Team, 0, len(c.teams))
	for _, team := range c.teams {
		teams = append(teams, team)
	}
	return teams
}

// Player operations
func (c *DataCache) SetPlayer(player *models.Player) {
	c.teamMux.Lock()
	defer c.teamMux.Unlock()
	
	c.players[player.ID] = player
	c.setLastUpdated("players")
}

func (c *DataCache) GetPlayer(id string) (*models.Player, bool) {
	c.teamMux.RLock()
	defer c.teamMux.RUnlock()
	
	player, exists := c.players[id]
	return player, exists
}

func (c *DataCache) SetPlayerStats(stats *models.PlayerStats) {
	c.teamMux.Lock()
	defer c.teamMux.Unlock()
	
	c.playerStats[stats.PlayerID] = stats
	c.setLastUpdated("player_stats_" + stats.PlayerID)
}

func (c *DataCache) GetPlayerStats(playerID string) (*models.PlayerStats, bool) {
	c.teamMux.RLock()
	defer c.teamMux.RUnlock()
	
	stats, exists := c.playerStats[playerID]
	return stats, exists
}

// Rankings operations
func (c *DataCache) SetRankings(category, format string, rankings *models.Rankings) {
	c.rankingsMux.Lock()
	defer c.rankingsMux.Unlock()
	
	key := category + "_" + format
	c.rankings[key] = rankings
	c.setLastUpdated("rankings_" + key)
}

func (c *DataCache) GetRankings(category, format string) (*models.Rankings, bool) {
	c.rankingsMux.RLock()
	defer c.rankingsMux.RUnlock()
	
	key := category + "_" + format
	rankings, exists := c.rankings[key]
	return rankings, exists
}

// Utility methods
func (c *DataCache) setLastUpdated(key string) {
	c.metaMux.Lock()
	defer c.metaMux.Unlock()
	
	c.lastUpdated[key] = time.Now()
}

func (c *DataCache) GetLastUpdated(key string) (time.Time, bool) {
	c.metaMux.RLock()
	defer c.metaMux.RUnlock()
	
	timestamp, exists := c.lastUpdated[key]
	return timestamp, exists
}

// Clear cache methods for testing or reset
func (c *DataCache) ClearAll() {
	c.matchesMux.Lock()
	c.scorecardMux.Lock()
	c.commentaryMux.Lock()
	c.tournamentMux.Lock()
	c.teamMux.Lock()
	c.rankingsMux.Lock()
	c.metaMux.Lock()
	
	defer func() {
		c.matchesMux.Unlock()
		c.scorecardMux.Unlock()
		c.commentaryMux.Unlock()
		c.tournamentMux.Unlock()
		c.teamMux.Unlock()
		c.rankingsMux.Unlock()
		c.metaMux.Unlock()
	}()
	
	c.matches = make(map[string]*models.Match)
	c.liveMatches = make(map[string]*models.Match)
	c.scorecards = make(map[string]*models.Scorecard)
	c.commentary = make(map[string]*models.Commentary)
	c.tournaments = make(map[string]*models.Tournament)
	c.series = make(map[string]*models.Series)
	c.teams = make(map[string]*models.Team)
	c.players = make(map[string]*models.Player)
	c.playerStats = make(map[string]*models.PlayerStats)
	c.rankings = make(map[string]*models.Rankings)
	c.lastUpdated = make(map[string]time.Time)
}
