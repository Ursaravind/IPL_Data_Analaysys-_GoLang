package analysis

func ForeignUmpires() {
	umpires, err := LoadUmpires("data/umpires.csv")
	if err != nil {
		panic(err)
	}
	countryCount := make(map[string]int)
	for _, ump := range umpires {
		if ump.Country != "India" {
			countryCount[ump.Country]++
		}
	}

	var countries []string
	var counts []float64
	for country, count := range countryCount {
		countries = append(countries, country)
		counts = append(counts, float64(count))
	}
	BarPlot("Foreign IPL Umpires by Country", countries, counts, "src/plots/foreign_umpires.png")
}
