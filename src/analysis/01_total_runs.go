package analysis

import (
	// "fmt"
)
func TotalRunsByEachTeam() {
	deliveries, _ := LoadDeliveries("data/deliveries.csv")

	totalScore := make(map[string]int)
	for _, delivery := range deliveries {
		team := delivery.BattingTeam
		totalScore[team] += delivery.TotalRuns

	}
	var teams []string
	var runs []float64
	for team,score := range totalScore{
		teams = append(teams, team)
		runs = append(runs, float64(score))
	}
	BarPlot("Total Runs by Team",teams,runs,"src/plots/team_runs.png")

}