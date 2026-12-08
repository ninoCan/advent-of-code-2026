package aoc

import (
	"fmt"
	"image/color"
	"log"
	"runtime"
	"time"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

func Spinner(cycle *int) rune {
	if cycle == nil {
		states := []rune{'|', '/', '-', '\\'}
		return states[time.Now().UnixMilli()%4]
	}
	states := []rune{'|', '/', '-', '\\'}
	return states[*cycle%4]
}

func PrintProgress(cycle int, known int, total int, flush ...bool) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	const mib = 1024 * 1024
	var flusher, end string
	if len(flush) > 0 {
		flusher = "\r"
		end = ""
	} else {
		flusher = ""
		end = "\n"
	}
	theString := flusher + "%d %c Progress: %f.0 %d out of %d - Heap: %.2f MiB - Total heap: %.2f MiB" + end
	fmt.Printf(theString, cycle, Spinner(&cycle), float64(known)/float64(total)*100, known, total, float64(m.HeapAlloc)/mib, float64(m.TotalAlloc)/mib)
}

func GiveUp(counter int, threshold int) bool {
	return threshold == counter
}

func Scatterplot(points plotter.XYs) {
	p := plot.New()

	p.Title.Text = "Scatter plot"
	p.X.Label.Text = "X"
	p.Y.Label.Text = "Y"

	scatter, err := plotter.NewScatter(points)
	if err != nil {
		log.Fatal(err)
	}

	scatter.GlyphStyle.Color = color.RGBA{50, 105, 179, 255}
	scatter.GlyphStyle.Radius = vg.Points(3)

	p.Add(plotter.NewGrid(), scatter)

	if err := p.Save(
		6*vg.Inch,
		4*vg.Inch,
		"scatter.svg",
	); err != nil {
		log.Fatal(err)
	}
}
