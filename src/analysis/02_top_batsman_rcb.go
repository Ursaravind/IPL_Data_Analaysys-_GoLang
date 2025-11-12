package analysis

import (
	"sort"
)

func TopBatsmanRcb() {
	deliveries, err := LoadDeliveries("data/deliveries.csv")
	if err != nil {
		panic(err)
	}
	batmansRuns := make(map[string]int)

	for _, delivery := range deliveries {
		if delivery.BattingTeam == "Royal Challengers Bangalore" {
			batsman := delivery.Batsman
			batmansRuns[batsman] += delivery.BatsmanRuns

		}
	}

	type pair struct{
		Name string
		Runs int
	}
	var sorted []pair
	for name,runs := range batmansRuns{
		sorted = append(sorted, pair{name,runs})
	}

	sort.Slice(sorted,func(i,j int) bool{
		return sorted[i].Runs > sorted[j].Runs
	})
	topN := 10
	if len(sorted) < topN{
		topN = len(sorted)
	}
	var batsmen []string
	var runs []float64
	for i:=0; i<topN; i++ {
		batsmen = append(batsmen, sorted[i].Name)
		runs = append(runs, float64(sorted[i].Runs))
	}
	BarPlot("RCB Batsmen Runs", batsmen[0:10], runs, "src/plots/rcb_batsmen.png")

}
