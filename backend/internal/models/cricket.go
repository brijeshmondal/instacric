package models

import "time"

// Match represents a cricket match
type Match struct {
	ID                 string            `json:"id"`
	Title              string            `json:"title"`
	ShortTitle         string            `json:"short_title"`
	SubTitle           string            `json:"subtitle"`
	MatchType          string            `json:"match_type"`
	Status             string            `json:"status"`
	StatusNote         string            `json:"status_note"`
	Venue              Venue             `json:"venue"`
	DateTimeGMT        time.Time         `json:"datetime_gmt"`
	Teams              []Team            `json:"teams"`
	TossWinner         *Team             `json:"toss_winner,omitempty"`
	TossChoice         string            `json:"toss_choice,omitempty"`
	MatchWinner        *Team             `json:"match_winner,omitempty"`
	SeriesID           string            `json:"series_id"`
	SeriesName         string            `json:"series_name"`
	Fantasy            Fantasy           `json:"fantasy"`
	Live               bool              `json:"live"`
	Result             string            `json:"result,omitempty"`
	MatchStarted       bool              `json:"match_started"`
	MatchEnded         bool              `json:"match_ended"`
	LastUpdated        time.Time         `json:"last_updated"`
}

// Team represents a cricket team
type Team struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Code     string `json:"code"`
	Image    string `json:"image"`
	Score    *Score `json:"score,omitempty"`
}

// Score represents team's score
type Score struct {
	Runs    int `json:"runs"`
	Wickets int `json:"wickets"`
	Overs   float64 `json:"overs"`
	Balls   int `json:"balls"`
}

// Venue represents match venue
type Venue struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Location string `json:"location"`
	Country  string `json:"country"`
	Timezone string `json:"timezone"`
}

// Fantasy represents fantasy points
type Fantasy struct {
	Caption     string `json:"caption"`
	TotalCredit int    `json:"total_credit"`
}

// Scorecard represents detailed scorecard
type Scorecard struct {
	MatchID    string     `json:"match_id"`
	Innings    []Innings  `json:"innings"`
	LastUpdate time.Time  `json:"last_update"`
}

// Innings represents an innings
type Innings struct {
	ID         string        `json:"id"`
	Name       string        `json:"name"`
	ShortName  string        `json:"short_name"`
	TeamID     string        `json:"team_id"`
	BattingStats BattingStats `json:"batting_stats"`
	BowlingStats BowlingStats `json:"bowling_stats"`
	Extras      Extras        `json:"extras"`
	TotalRuns   int           `json:"total_runs"`
	TotalWickets int          `json:"total_wickets"`
	TotalOvers  float64       `json:"total_overs"`
}

// BattingStats represents batting statistics
type BattingStats struct {
	Batsmen []Batsman `json:"batsmen"`
}

// BowlingStats represents bowling statistics
type BowlingStats struct {
	Bowlers []Bowler `json:"bowlers"`
}

// Batsman represents a batsman's stats
type Batsman struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Runs         int    `json:"runs"`
	Balls        int    `json:"balls"`
	Fours        int    `json:"fours"`
	Sixes        int    `json:"sixes"`
	StrikeRate   float64 `json:"strike_rate"`
	HowOut       string  `json:"how_out,omitempty"`
	BowlerID     string  `json:"bowler_id,omitempty"`
	FielderID    string  `json:"fielder_id,omitempty"`
	Batting      bool    `json:"batting"`
}

// Bowler represents a bowler's stats
type Bowler struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Overs      float64 `json:"overs"`
	Maidens    int     `json:"maidens"`
	Runs       int     `json:"runs"`
	Wickets    int     `json:"wickets"`
	Economy    float64 `json:"economy"`
	Bowling    bool    `json:"bowling"`
}

// Extras represents extra runs
type Extras struct {
	Byes     int `json:"byes"`
	LegByes  int `json:"leg_byes"`
	Wides    int `json:"wides"`
	NoBalls  int `json:"no_balls"`
	Penalty  int `json:"penalty"`
	Total    int `json:"total"`
}

// Commentary represents ball-by-ball commentary
type Commentary struct {
	MatchID     string              `json:"match_id"`
	Comments    []CommentaryItem    `json:"comments"`
	LastUpdate  time.Time           `json:"last_update"`
}

// CommentaryItem represents a single commentary entry
type CommentaryItem struct {
	ID          string    `json:"id"`
	Over        float64   `json:"over"`
	Ball        int       `json:"ball"`
	BatsmanID   string    `json:"batsman_id"`
	BowlerID    string    `json:"bowler_id"`
	Comment     string    `json:"comment"`
	Event       string    `json:"event"`
	Runs        int       `json:"runs"`
	Timestamp   time.Time `json:"timestamp"`
}

// Over represents over-by-over data
type Over struct {
	OverNumber int    `json:"overNumber"`
	InningsID  int    `json:"inningsId"`
	Balls      []Ball `json:"balls"`
	Runs       int    `json:"runs"`
	Wickets    int    `json:"wickets"`
}

// Ball represents individual ball data
type Ball struct {
	BallNumber int    `json:"ballNumber"`
	Runs       int    `json:"runs"`
	Extras     int    `json:"extras"`
	BallType   string `json:"ballType"` // "legal", "wide", "no-ball", "bye", "leg-bye"
	Bowler     string `json:"bowler"`
	Batsman    string `json:"batsman"`
	Commentary string `json:"commentary"`
	Wicket     *struct {
		Type       string `json:"type"`       // "bowled", "caught", "lbw", etc.
		Player     string `json:"player"`     // player who got out
		Fielder    string `json:"fielder"`    // fielder involved (if any)
		Bowler     string `json:"bowler"`     // bowler who took wicket
	} `json:"wicket,omitempty"`
}

// Tournament represents a cricket tournament
type Tournament struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	ShortName   string    `json:"short_name"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	Status      string    `json:"status"`
	MatchType   string    `json:"match_type"`
	Category    string    `json:"category"`
}

// Series represents a cricket series
type Series struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	StartDate    time.Time `json:"start_date"`
	EndDate      time.Time `json:"end_date"`
	ODI          int       `json:"odi"`
	T20          int       `json:"t20"`
	Test         int       `json:"test"`
	Squads       int       `json:"squads"`
	Matches      int       `json:"matches"`
}

// Player represents a cricket player
type Player struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	TeamID      string `json:"team_id"`
	TeamName    string `json:"team_name"`
	Role        string `json:"role"`
	BattingStyle string `json:"batting_style"`
	BowlingStyle string `json:"bowling_style"`
	Image       string `json:"image"`
}

// PlayerStats represents player statistics
type PlayerStats struct {
	PlayerID    string      `json:"player_id"`
	Batting     BattingAvg  `json:"batting"`
	Bowling     BowlingAvg  `json:"bowling"`
	LastUpdated time.Time   `json:"last_updated"`
}

// BattingAvg represents batting averages
type BattingAvg struct {
	Matches     int     `json:"matches"`
	Innings     int     `json:"innings"`
	Runs        int     `json:"runs"`
	HighScore   int     `json:"high_score"`
	Average     float64 `json:"average"`
	StrikeRate  float64 `json:"strike_rate"`
	Centuries   int     `json:"centuries"`
	HalfCenturies int   `json:"half_centuries"`
}

// BowlingAvg represents bowling averages
type BowlingAvg struct {
	Matches     int     `json:"matches"`
	Innings     int     `json:"innings"`
	Wickets     int     `json:"wickets"`
	Runs        int     `json:"runs"`
	BestBowling string  `json:"best_bowling"`
	Average     float64 `json:"average"`
	Economy     float64 `json:"economy"`
	StrikeRate  float64 `json:"strike_rate"`
}

// Rankings represents team/player rankings
type Rankings struct {
	Category    string          `json:"category"`
	Format      string          `json:"format"`
	Teams       []TeamRanking   `json:"teams,omitempty"`
	Players     []PlayerRanking `json:"players,omitempty"`
	LastUpdated time.Time       `json:"last_updated"`
}

// TeamRanking represents team ranking
type TeamRanking struct {
	Position int    `json:"position"`
	TeamID   string `json:"team_id"`
	TeamName string `json:"team_name"`
	Rating   int    `json:"rating"`
	Points   int    `json:"points"`
}

// PlayerRanking represents player ranking
type PlayerRanking struct {
	Position   int    `json:"position"`
	PlayerID   string `json:"player_id"`
	PlayerName string `json:"player_name"`
	TeamID     string `json:"team_id"`
	Rating     int    `json:"rating"`
	Points     int    `json:"points"`
}
