package analysis

import (
	// "fmt"
	"github.com/gocarina/gocsv"
	"os"
	// "golang.org/x/tools/go/callgraph/rta"
)

// -------------------- Structs --------------------

// Deliveries.csv
type Delivery struct {
	MatchID         int    `csv:"match_id"`
	Inning          int    `csv:"inning"`
	BattingTeam     string `csv:"batting_team"`
	BowlingTeam     string `csv:"bowling_team"`
	Over            int    `csv:"over"`
	Ball            int    `csv:"ball"`
	Batsman         string `csv:"batsman"`
	NonStriker      string `csv:"non_striker"`
	Bowler          string `csv:"bowler"`
	IsSuperOver     int    `csv:"is_super_over"`
	WideRuns        int    `csv:"wide_runs"`
	ByeRuns         int    `csv:"bye_runs"`
	LegbyeRuns      int    `csv:"legbye_runs"`
	NoballRuns      int    `csv:"noball_runs"`
	PenaltyRuns     int    `csv:"penalty_runs"`
	BatsmanRuns     int    `csv:"batsman_runs"`
	ExtraRuns       int    `csv:"extra_runs"`
	TotalRuns       int    `csv:"total_runs"`
	PlayerDismissed string `csv:"player_dismissed"`
	DismissalKind   string `csv:"dismissal_kind"`
	Fielder         string `csv:"fielder"`
}

// Matches.csv
type Match struct {
	ID            int    `csv:"id"`
	Season        int    `csv:"season"`
	City          string `csv:"city"`
	Date          string `csv:"date"`
	Team1         string `csv:"team1"`
	Team2         string `csv:"team2"`
	TossWinner    string `csv:"toss_winner"`
	TossDecision  string `csv:"toss_decision"`
	Result        string `csv:"result"`
	DLApplied     int    `csv:"dl_applied"`
	Winner        string `csv:"winner"`
	WinByRuns     int    `csv:"win_by_runs"`
	WinByWickets  int    `csv:"win_by_wickets"`
	PlayerOfMatch string `csv:"player_of_match"`
	Venue         string `csv:"venue"`
	Umpire1       string `csv:"umpire1"`
	Umpire2       string `csv:"umpire2"`
	Umpire3       string `csv:"umpire3"`
}

// Umpires.csv
type Umpire struct {
	Umpire  string `csv:"umpire"`
	Country string `csv:"country"`
}

func LoadDeliveries(path string) ([]*Delivery, error) {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, os.ModePerm)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	deliveries := []*Delivery{}
	if err := gocsv.UnmarshalFile(file, &deliveries); err != nil {
		return nil, err
	}
	return deliveries, nil
}

func LoadUmpires(path string) ([]*Umpire, error) {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, os.ModePerm)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	umpires := []*Umpire{}
	if err := gocsv.UnmarshalFile(file,&umpires); err !=nil{
		return  nil,err
	}
	return  umpires,nil
}


func LoadMatches(path string) ([]*Match, error) {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, os.ModePerm)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	matches := []*Match{}
	if err := gocsv.UnmarshalFile(file,&matches); err !=nil{
		return  nil,err
	}
	return  matches,nil
}


