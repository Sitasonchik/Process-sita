package gui

import (
	"fmt"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type loadBar struct {
	widget.BaseWidget
	percent   float64
	available bool
}

func newLoadBar() *loadBar {
	b := &loadBar{}
	b.ExtendBaseWidget(b)
	return b
}

func (b *loadBar) set(percent float64, available bool) {
	if math.IsNaN(percent) {
		available = false
		percent = 0
	}
	b.percent = math.Max(0, math.Min(100, percent))
	b.available = available
	b.Refresh()
}

func (b *loadBar) CreateRenderer() fyne.WidgetRenderer {
	track := canvas.NewRectangle(color.NRGBA{R: 45, G: 55, B: 50, A: 255})
	fill := canvas.NewRectangle(green)
	return &loadBarRenderer{bar: b, track: track, fill: fill}
}

type loadBarRenderer struct {
	bar         *loadBar
	track, fill *canvas.Rectangle
}

func (r *loadBarRenderer) Layout(size fyne.Size) {
	const height float32 = 12
	y := (size.Height - height) / 2
	r.track.Move(fyne.NewPos(0, y))
	r.track.Resize(fyne.NewSize(size.Width, height))
	r.fill.Move(fyne.NewPos(0, y))
	width := float32(0)
	if r.bar.available {
		width = size.Width * float32(r.bar.percent/100)
	}
	r.fill.Resize(fyne.NewSize(width, height))
	r.track.Refresh()
	r.fill.Refresh()
}

func (r *loadBarRenderer) MinSize() fyne.Size           { return fyne.NewSize(40, 20) }
func (r *loadBarRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.track, r.fill} }
func (r *loadBarRenderer) Destroy()                     {}
func (r *loadBarRenderer) Refresh() {
	r.fill.FillColor = green
	if r.bar.percent >= 85 {
		r.fill.FillColor = red
	} else if r.bar.percent >= 60 {
		r.fill.FillColor = yellow
	}
	r.Layout(r.bar.Size())
}

type meterRow struct {
	object *fyne.Container
	bar    *loadBar
	value  *canvas.Text
}

func newMeterRow(name string) *meterRow {
	label := terminalText(name, foreground)
	value := terminalText("   n/a", foreground)
	bar := newLoadBar()
	return &meterRow{
		object: container.NewBorder(nil, nil, label, value, bar),
		bar:    bar,
		value:  value,
	}
}

func (m *meterRow) set(percent float64, available bool) {
	m.bar.set(percent, available)
	if m.bar.available {
		m.value.Text = fmt.Sprintf("%5.1f%%", m.bar.percent)
	} else {
		m.value.Text = "   n/a"
	}
	m.value.Refresh()
}
