package external

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"instacric-backend/internal/models"
)

const (
	RAPIDAPI_BASE_URL = "https://cricbuzz-cricket.p.rapidapi.com"
	CACHE_DIR         = "./data/cache"
	STATIC_DATA_TTL   = 24 * time.Hour // 24 hours for static data
)

// APIClient represents the external cricket API client
type APIClient struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
	apiHost    string
	cacheDir   string
}

// NewAPIClient creates a new API client instance
func NewAPIClient() *APIClient {
	// Get API credentials from environment variables
	apiKey := os.Getenv("RAPIDAPI_KEY")
	if apiKey == "" {
		apiKey = "989fd5ee70msh0e554fa74327797p16d439jsn8768eb9fa196" // fallback
		log.Println("Warning: Using fallback API key. Set RAPIDAPI_KEY environment variable.")
	}
	
	apiHost := os.Getenv("RAPIDAPI_HOST")
	if apiHost == "" {
		apiHost = "cricbuzz-cricket.p.rapidapi.com" // default
	}

	// Ensure cache directory exists
	cacheDir := CACHE_DIR
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		log.Printf("Warning: Failed to create cache directory: %v", err)
	}

	return &APIClient{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		baseURL:  RAPIDAPI_BASE_URL,
		apiKey:   apiKey,
		apiHost:  apiHost,
		cacheDir: cacheDir,
	}
}

// makeRequest handles HTTP requests to the cricket API
func (c *APIClient) makeRequest(endpoint string) ([]byte, error) {
	url := c.baseURL + endpoint
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add required headers for RapidAPI
	req.Header.Add("X-RapidAPI-Key", c.apiKey)
	req.Header.Add("X-RapidAPI-Host", c.apiHost)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return body, nil
}

// getCachedData retrieves cached data if available and not expired
func (c *APIClient) getCachedData(filename string, ttl time.Duration) ([]byte, bool) {
	filepath := filepath.Join(c.cacheDir, filename)
	
	info, err := os.Stat(filepath)
	if err != nil {
		return nil, false
	}

	// Check if cache is expired
	if time.Since(info.ModTime()) > ttl {
		return nil, false
	}

	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, false
	}

	return data, true
}

// saveToCache saves data to cache file
func (c *APIClient) saveToCache(filename string, data []byte) error {
	filepath := filepath.Join(c.cacheDir, filename)
	return os.WriteFile(filepath, data, 0644)
}

// GetLiveMatches fetches current live matches from the external API
func (c *APIClient) GetLiveMatches() ([]models.Match, error) {
	// First try to get from cache
	cacheFile := "live_matches.json"
	if cachedData, found := c.getCachedData(cacheFile, 10*time.Minute); found {
		log.Println("🔄 Using cached live matches data")
		
		var response struct {
			TypeMatches []struct {
				MatchType   string `json:"matchType"`
				SeriesMatches []struct {
					SeriesAdWrapper struct {
						SeriesName string `json:"seriesName"`
						Matches []struct {
							MatchInfo struct {
								MatchId         int    `json:"matchId"`
								MatchDesc       string `json:"matchDesc"`
								MatchFormat     string `json:"matchFormat"`
								StartDate       string `json:"startDate"`
								EndDate         string `json:"endDate"`
								State           string `json:"state"`
								Status          string `json:"status"`
								Team1           struct {
									TeamId   int    `json:"teamId"`
									TeamName string `json:"teamName"`
									TeamSName string `json:"teamSName"`
								} `json:"team1"`
								Team2           struct {
									TeamId   int    `json:"teamId"`
									TeamName string `json:"teamName"`
									TeamSName string `json:"teamSName"`
								} `json:"team2"`
								VenueInfo       struct {
									Ground   string `json:"ground"`
									City     string `json:"city"`
									Timezone string `json:"timezone"`
								} `json:"venueInfo"`
							} `json:"matchInfo"`
							MatchScore struct {
								Team1Score struct {
									Inngs1 struct {
										InningsID int     `json:"inningsId"`
										Runs      int     `json:"runs"`
										Wickets   int     `json:"wickets"`
										Overs     float64 `json:"overs"`
									} `json:"inngs1"`
									Inngs2 struct {
										InningsID int     `json:"inningsId"`
										Runs      int     `json:"runs"`
										Wickets   int     `json:"wickets"`
										Overs     float64 `json:"overs"`
									} `json:"inngs2"`
								} `json:"team1Score"`
								Team2Score struct {
									Inngs1 struct {
										InningsID int     `json:"inningsId"`
										Runs      int     `json:"runs"`
										Wickets   int     `json:"wickets"`
										Overs     float64 `json:"overs"`
									} `json:"inngs1"`
									Inngs2 struct {
										InningsID int     `json:"inningsId"`
										Runs      int     `json:"runs"`
										Wickets   int     `json:"wickets"`
										Overs     float64 `json:"overs"`
									} `json:"inngs2"`
								} `json:"team2Score"`
							} `json:"matchScore"`
						} `json:"matches"`
					} `json:"seriesAdWrapper"`
				} `json:"seriesMatches"`
			} `json:"typeMatches"`
		}
		
		if err := json.Unmarshal(cachedData, &response); err != nil {
			log.Printf("Error unmarshaling cached data: %v", err)
			// Fall through to fetch fresh data
		} else {
			return c.parseMatchesFromResponse(response), nil
		}
	}

	log.Println("🌐 Fetching live matches from external API...")
	data, err := c.makeRequest("/matches/v1/live")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch live matches: %w", err)
	}

	// Save to cache
	if err := c.saveToCache(cacheFile, data); err != nil {
		log.Printf("Warning: Failed to save live matches to cache: %v", err)
	}

	var response struct {
		TypeMatches []struct {
			MatchType   string `json:"matchType"`
			SeriesMatches []struct {
				SeriesAdWrapper struct {
					SeriesName string `json:"seriesName"`
					Matches []struct {
						MatchInfo struct {
							MatchId         int    `json:"matchId"`
							MatchDesc       string `json:"matchDesc"`
							MatchFormat     string `json:"matchFormat"`
							StartDate       string `json:"startDate"`
							EndDate         string `json:"endDate"`
							State           string `json:"state"`
							Status          string `json:"status"`
							Team1           struct {
								TeamId   int    `json:"teamId"`
								TeamName string `json:"teamName"`
								TeamSName string `json:"teamSName"`
							} `json:"team1"`
							Team2           struct {
								TeamId   int    `json:"teamId"`
								TeamName string `json:"teamName"`
								TeamSName string `json:"teamSName"`
							} `json:"team2"`
							VenueInfo       struct {
								Ground   string `json:"ground"`
								City     string `json:"city"`
								Timezone string `json:"timezone"`
							} `json:"venueInfo"`
						} `json:"matchInfo"`
						MatchScore struct {
							Team1Score struct {
								Inngs1 struct {
									InningsID int     `json:"inningsId"`
									Runs      int     `json:"runs"`
									Wickets   int     `json:"wickets"`
									Overs     float64 `json:"overs"`
								} `json:"inngs1"`
								Inngs2 struct {
									InningsID int     `json:"inningsId"`
									Runs      int     `json:"runs"`
									Wickets   int     `json:"wickets"`
									Overs     float64 `json:"overs"`
								} `json:"inngs2"`
							} `json:"team1Score"`
							Team2Score struct {
								Inngs1 struct {
									InningsID int     `json:"inningsId"`
									Runs      int     `json:"runs"`
									Wickets   int     `json:"wickets"`
									Overs     float64 `json:"overs"`
								} `json:"inngs1"`
								Inngs2 struct {
									InningsID int     `json:"inningsId"`
									Runs      int     `json:"runs"`
									Wickets   int     `json:"wickets"`
									Overs     float64 `json:"overs"`
								} `json:"inngs2"`
							} `json:"team2Score"`
						} `json:"matchScore"`
					} `json:"matches"`
				} `json:"seriesAdWrapper"`
			} `json:"seriesMatches"`
		} `json:"typeMatches"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("failed to parse live matches response: %w", err)
	}

	return c.parseMatchesFromResponse(response), nil
}

// parseMatchesFromResponse converts API response to internal match model
func (c *APIClient) parseMatchesFromResponse(response struct {
	TypeMatches []struct {
		MatchType   string `json:"matchType"`
		SeriesMatches []struct {
			SeriesAdWrapper struct {
				SeriesName string `json:"seriesName"`
				Matches []struct {
					MatchInfo struct {
						MatchId         int    `json:"matchId"`
						MatchDesc       string `json:"matchDesc"`
						MatchFormat     string `json:"matchFormat"`
						StartDate       string `json:"startDate"`
						EndDate         string `json:"endDate"`
						State           string `json:"state"`
						Status          string `json:"status"`
						Team1           struct {
							TeamId   int    `json:"teamId"`
							TeamName string `json:"teamName"`
							TeamSName string `json:"teamSName"`
						} `json:"team1"`
						Team2           struct {
							TeamId   int    `json:"teamId"`
							TeamName string `json:"teamName"`
							TeamSName string `json:"teamSName"`
						} `json:"team2"`
						VenueInfo       struct {
							Ground   string `json:"ground"`
							City     string `json:"city"`
							Timezone string `json:"timezone"`
						} `json:"venueInfo"`
					} `json:"matchInfo"`
					MatchScore struct {
						Team1Score struct {
							Inngs1 struct {
								InningsID int     `json:"inningsId"`
								Runs      int     `json:"runs"`
								Wickets   int     `json:"wickets"`
								Overs     float64 `json:"overs"`
							} `json:"inngs1"`
							Inngs2 struct {
								InningsID int     `json:"inningsId"`
								Runs      int     `json:"runs"`
								Wickets   int     `json:"wickets"`
								Overs     float64 `json:"overs"`
							} `json:"inngs2"`
						} `json:"team1Score"`
						Team2Score struct {
							Inngs1 struct {
								InningsID int     `json:"inningsId"`
								Runs      int     `json:"runs"`
								Wickets   int     `json:"wickets"`
								Overs     float64 `json:"overs"`
							} `json:"inngs1"`
							Inngs2 struct {
								InningsID int     `json:"inningsId"`
								Runs      int     `json:"runs"`
								Wickets   int     `json:"wickets"`
								Overs     float64 `json:"overs"`
							} `json:"inngs2"`
						} `json:"team2Score"`
					} `json:"matchScore"`
				} `json:"matches"`
			} `json:"seriesAdWrapper"`
		} `json:"seriesMatches"`
	} `json:"typeMatches"`
}) []models.Match {
	var matches []models.Match

	for _, typeMatch := range response.TypeMatches {
		for _, seriesMatch := range typeMatch.SeriesMatches {
			for _, match := range seriesMatch.SeriesAdWrapper.Matches {
				cricketMatch := models.Match{
					ID:          fmt.Sprintf("%d", match.MatchInfo.MatchId),
					Title:       match.MatchInfo.MatchDesc,
					MatchType:   match.MatchInfo.MatchFormat,
					SeriesName:  seriesMatch.SeriesAdWrapper.SeriesName,
					Status:      match.MatchInfo.Status,
					Teams: []models.Team{
						{
							ID:   fmt.Sprintf("%d", match.MatchInfo.Team1.TeamId),
							Name: match.MatchInfo.Team1.TeamName,
							Code: match.MatchInfo.Team1.TeamSName,
							Score: &models.Score{
								Runs:    match.MatchScore.Team1Score.Inngs1.Runs,
								Wickets: match.MatchScore.Team1Score.Inngs1.Wickets,
								Overs:   match.MatchScore.Team1Score.Inngs1.Overs,
							},
						},
						{
							ID:   fmt.Sprintf("%d", match.MatchInfo.Team2.TeamId),
							Name: match.MatchInfo.Team2.TeamName,
							Code: match.MatchInfo.Team2.TeamSName,
							Score: &models.Score{
								Runs:    match.MatchScore.Team2Score.Inngs1.Runs,
								Wickets: match.MatchScore.Team2Score.Inngs1.Wickets,
								Overs:   match.MatchScore.Team2Score.Inngs1.Overs,
							},
						},
					},
					Venue: models.Venue{
						Name:     match.MatchInfo.VenueInfo.Ground,
						Location: match.MatchInfo.VenueInfo.City,
						Timezone: match.MatchInfo.VenueInfo.Timezone,
					},
				}
				matches = append(matches, cricketMatch)
			}
		}
	}

	return matches
}

// RefreshStaticData forces a refresh of static/cached data
func (c *APIClient) RefreshStaticData() error {
	log.Println("�� Refreshing static data cache...")
	
	// Remove live matches cache
	liveMatchesCache := filepath.Join(c.cacheDir, "live_matches.json")
	if err := os.Remove(liveMatchesCache); err != nil && !os.IsNotExist(err) {
		log.Printf("Warning: Failed to remove live matches cache: %v", err)
	}

	// Remove all match details cache files
	files, err := filepath.Glob(filepath.Join(c.cacheDir, "match_*_details.json"))
	if err != nil {
		log.Printf("Warning: Failed to list match details cache files: %v", err)
	} else {
		for _, file := range files {
			if err := os.Remove(file); err != nil {
				log.Printf("Warning: Failed to remove cache file %s: %v", file, err)
			}
		}
	}

	// Remove all commentary cache files
	files, err = filepath.Glob(filepath.Join(c.cacheDir, "match_*_commentary.json"))
	if err != nil {
		log.Printf("Warning: Failed to list commentary cache files: %v", err)
	} else {
		for _, file := range files {
			if err := os.Remove(file); err != nil {
				log.Printf("Warning: Failed to remove cache file %s: %v", file, err)
			}
		}
	}

	log.Println("✅ Static data cache refreshed")
	return nil
}

// GetMatchDetails and GetCommentary methods - simplified for now
func (c *APIClient) GetMatchDetails(matchID int) (*models.Match, error) {
	// For now, return a dummy match - this would be implemented later
	return &models.Match{
		ID:         fmt.Sprintf("%d", matchID),
		Title:      "Sample Match",
		MatchType:  "T20",
		Status:     "Live",
	}, nil
}

func (c *APIClient) GetCommentary(matchID int) (*models.Commentary, error) {
	// For now, return dummy commentary - this would be implemented later
	comments := []models.CommentaryItem{
		{
			ID:      "1",
			Comment: "Welcome to the match!",
		},
		{
			ID:      "2", 
			Comment: "Great batting display",
		},
		{
			ID:      "3",
			Comment: "Excellent bowling",
		},
	}
	
	return &models.Commentary{
		MatchID:  fmt.Sprintf("%d", matchID),
		Comments: comments,
	}, nil
}

// parseOvers utility function (deprecated but kept for compatibility)
func parseOvers(oversStr string) float64 {
	if oversStr == "" {
		return 0.0
	}
	
	if overs, err := strconv.ParseFloat(oversStr, 64); err == nil {
		return overs
	}
	
	return 0.0
}

// GetRecentMatches is an alias for GetLiveMatches for backward compatibility
func (c *APIClient) GetRecentMatches() ([]models.Match, error) {
	return c.GetLiveMatches()
}

// GetScorecard fetches scorecard for a specific match
func (c *APIClient) GetScorecard(matchID int) (*models.Scorecard, error) {
	// For now, return a dummy scorecard - this would be implemented later
	return &models.Scorecard{
		MatchID: fmt.Sprintf("%d", matchID),
		Innings: []models.Innings{},
	}, nil
}

// GetUpcomingMatches fetches upcoming matches
func (c *APIClient) GetUpcomingMatches() ([]models.Match, error) {
	// For now, delegate to GetLiveMatches
	return c.GetLiveMatches()
}

// GetInternationalSeries fetches international series data
func (c *APIClient) GetInternationalSeries() ([]models.Series, error) {
	// For now, return dummy series data
	return []models.Series{}, nil
}

// GetInternationalTeams fetches international teams data
func (c *APIClient) GetInternationalTeams() ([]models.Team, error) {
	// For now, return dummy team data
	return []models.Team{}, nil
}

// GetPlayerRankings returns player rankings data
func (c *APIClient) GetPlayerRankings(format string) (*models.Rankings, error) {
	// Return dummy player rankings for now
	return &models.Rankings{
		Category: "players",
		Format:   format,
		Players: []models.PlayerRanking{
			{Position: 1, PlayerName: "Player 1", Rating: 900, Points: 1000},
			{Position: 2, PlayerName: "Player 2", Rating: 850, Points: 950},
		},
	}, nil
}

// GetTeamRankings returns team rankings data
func (c *APIClient) GetTeamRankings(matchType int) (*models.Rankings, error) {
	// Return dummy team rankings for now
	return &models.Rankings{
		Category: "teams",
		Format:   "test", // Default format
		Teams: []models.TeamRanking{
			{Position: 1, TeamName: "Team 1", Rating: 1200, Points: 1500},
			{Position: 2, TeamName: "Team 2", Rating: 1100, Points: 1400},
		},
	}, nil
}

// RefreshAllStaticData refreshes all static data
func (c *APIClient) RefreshAllStaticData() error {
	return c.RefreshStaticData()
}
