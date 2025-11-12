package analysis

import (
	"fmt"
	"math"
	"os"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/plotutil"
	"gonum.org/v1/plot/vg"
)

func BarPlot(title string, labels []string, values []float64, filename string) {
	p := plot.New()
	p.Title.Text = title
	p.Y.Label.Text = "Total Runs"
	p.X.Label.Text = "Teams"

	vals := plotter.Values(values)

	bar, err := plotter.NewBarChart(vals, vg.Points(20))
	if err != nil {
		panic(err)
	}
	bar.LineStyle.Width = vg.Length(0)
	bar.Color = plotutil.Color(0)

	p.Add(bar)
	p.NominalX(labels...)
	p.X.Tick.Label.Rotation = math.Pi / 6
	p.X.Tick.Label.XAlign = -1
	p.X.Tick.Label.YAlign = -4.5
	os.MkdirAll("src/plots", os.ModePerm)
	p.Save(8*vg.Inch, 5*vg.Inch, filename)
	fmt.Printf("Bar plot saved to %s\n", filename)
}
