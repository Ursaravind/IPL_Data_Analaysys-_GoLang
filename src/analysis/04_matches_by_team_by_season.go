package analysis

import (
    "fmt"
    "image/color"
    "os"
    "sort"

    "gonum.org/v1/plot"
    "gonum.org/v1/plot/plotter"
    "gonum.org/v1/plot/vg"
)

// MatchesByTeamBySeason plots grouped bar chart using reusable loader
func MatchesByTeamBySeason() {
    matches, err := LoadMatches("data/matches.csv")
    if err != nil {
        panic(err)
    }

    // season → team → match count
    matchCount := make(map[int]map[string]int)
    teamSet := make(map[string]bool)

    for _, match := range matches {
        if _, ok := matchCount[match.Season]; !ok {
            matchCount[match.Season] = make(map[string]int)
        }
        matchCount[match.Season][match.Team1]++
        matchCount[match.Season][match.Team2]++
        teamSet[match.Team1] = true
        teamSet[match.Team2] = true
    }

    // Sorted seasons and teams
    var seasons []int
    for season := range matchCount {
        seasons = append(seasons, season)
    }
    sort.Ints(seasons)

    var teams []string
    for team := range teamSet {
        teams = append(teams, team)
    }
    sort.Strings(teams)

    // Team colors
    teamColors := map[string]color.RGBA{
        "Chennai Super Kings":         {66, 133, 244, 255},
        "Deccan Chargers":             {234, 67, 53, 255},
        "Delhi Daredevils":            {251, 188, 5, 255},
        "Delhi Capitals":              {251, 188, 5, 255},
        "Gujarat Lions":               {52, 168, 83, 255},
        "Kings XI Punjab":             {142, 68, 173, 255},
        "Kochi Tuskers Kerala":        {0, 188, 212, 255},
        "Kolkata Knight Riders":       {255, 87, 34, 255},
        "Mumbai Indians":              {205, 220, 57, 255},
        "Pune Warriors":               {233, 30, 99, 255},
        "Rajasthan Royals":            {63, 81, 181, 255},
        "Rising Pune Supergiant":      {0, 150, 136, 255},
        "Rising Pune Supergiants":     {0, 150, 136, 255},
        "Royal Challengers Bangalore": {255, 235, 59, 255},
        "Sunrisers Hyderabad":         {121, 85, 72, 255},
    }

    // Prepare bar data
    barWidth := vg.Points(8)
    groupGap := 1.5
    xPos := 0.0
    seasonXPositions := make([]float64, len(seasons))

    var xyData []struct {
        x      float64
        height float64
        color  color.RGBA
        team   string
    }

    for si, season := range seasons {
        var seasonTeams []string
        for _, team := range teams {
            if matchCount[season][team] > 0 {
                seasonTeams = append(seasonTeams, team)
            }
        }
        numTeams := len(seasonTeams)
        groupWidth := float64(numTeams)
        seasonCenter := xPos + groupWidth/2.0
        seasonXPositions[si] = seasonCenter

        for ti, team := range seasonTeams {
            barX := xPos + float64(ti)
            count := float64(matchCount[season][team])
            col := teamColors[team]
            if col == (color.RGBA{}) {
                col = color.RGBA{100, 100, 200, 255}
            }
            xyData = append(xyData, struct {
                x      float64
                height float64
                color  color.RGBA
                team   string
            }{barX, count, col, team})
        }
        xPos += groupWidth + groupGap
    }

    // Create plot
    p := plot.New()
    p.Title.Text = "Matches Played by Team by Season"
    p.Y.Label.Text = "Number of Matches"
    p.X.Label.Text = "Season"

    for _, d := range xyData {
        rect := plotter.Values{d.height}
        bars, err := plotter.NewBarChart(rect, barWidth)
        if err != nil {
            panic(err)
        }
        bars.Color = d.color
        bars.LineStyle.Width = vg.Points(0.4)
        bars.LineStyle.Color = color.RGBA{0, 0, 0, 40}
        bars.XMin = d.x
        p.Add(bars)
    }

    // Add legend
    teamLegend := make(map[string]color.RGBA)
    for _, d := range xyData {
        if _, exists := teamLegend[d.team]; !exists {
            teamLegend[d.team] = d.color
        }
    }
    var legendTeams []string
    for team := range teamLegend {
        legendTeams = append(legendTeams, team)
    }
    sort.Strings(legendTeams)
    for _, team := range legendTeams {
        dummy := plotter.Values{1}
        legendBar, _ := plotter.NewBarChart(dummy, barWidth)
        legendBar.Color = teamLegend[team]
        p.Legend.Add(team, legendBar)
    }

    // Custom season ticks
    p.X.Tick.Marker = customTicks{seasonXPositions, toStringSlice(seasons)}

    // Legend styling
    p.Legend.Top = true
    p.Legend.TextStyle.Font.Size = vg.Points(6.5)
    p.Y.Min = 0
    p.Y.Max = 18

    // Ensure folder and save
    os.MkdirAll("plots", os.ModePerm)
    if err := p.Save(18*vg.Inch, 6*vg.Inch, "plots/matches_by_team_season.png"); err != nil {
        panic(err)
    }
    fmt.Println("Chart saved to plots/matches_by_team_season.png")
}

// Helper: convert []int to []string
func toStringSlice(nums []int) []string {
    var out []string
    for _, n := range nums {
        out = append(out, fmt.Sprintf("%d", n))
    }
    return out
}

// Custom tick marker for season labels
type customTicks struct {
    positions []float64
    labels    []string
}

func (ct customTicks) Ticks(min, max float64) []plot.Tick {
    var ticks []plot.Tick
    for i, pos := range ct.positions {
        ticks = append(ticks, plot.Tick{
            Value: pos,
            Label: ct.labels[i],
        })
    }
    return ticks
}
