package gui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestMeterExpandsWithWindow(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	row := newMeterRow("CPU0  ")
	row.set(50, true)
	grid := container.NewGridWithColumns(2, row.object, newMeterRow("CPU1  ").object)
	line := separator()
	content := container.NewVBox(container.NewVBox(grid), line)
	window := test.NewWindow(container.NewStack(container.NewVScroll(container.NewPadded(content))))
	defer window.Close()
	window.Resize(fyne.NewSize(800, 500))
	initial := row.bar.Size().Width
	initialLine := line.Size().Width
	window.Resize(fyne.NewSize(1200, 500))
	after := row.bar.Size().Width
	if after <= initial {
		t.Fatalf("bar did not expand: %v -> %v", initial, after)
	}
	if line.Size().Width <= initialLine {
		t.Errorf("separator did not expand: %v -> %v", initialLine, line.Size().Width)
	}
	renderer := test.WidgetRenderer(row.bar).(*loadBarRenderer)
	if got := renderer.track.Size().Width; got != after {
		t.Errorf("track width = %v, want %v", got, after)
	}
	if got := renderer.fill.Size().Width; got != after/2 {
		t.Errorf("fill width = %v, want %v", got, after/2)
	}
}
func TestProcessPanelFillsRemainingSpace(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(theme.DefaultTheme())
	window := test.NewWindow(nil)
	defer window.Close()
	_, panel := newProcessView(window)
	header := terminalText("Metrics", foreground)
	layout := container.NewBorder(header, nil, nil, nil, panel)
	window.SetContent(layout)

	window.Resize(fyne.NewSize(800, 500))
	initial := panel.Size().Height
	window.Resize(fyne.NewSize(800, 700))
	if got := panel.Size().Height - initial; got != 200 {
		t.Fatalf("panel height increased by %v, want 200", got)
	}
	if got, want := panel.Size().Width, layout.Size().Width; got != want {
		t.Errorf("panel width = %v, want %v", got, want)
	}
}

func TestLoadBarLayout(t *testing.T) {
	bar := newLoadBar()
	bar.percent = 25
	bar.available = true
	renderer := bar.CreateRenderer().(*loadBarRenderer)

	for _, width := range []float32{200, 400} {
		renderer.Layout(fyne.NewSize(width, 20))
		if got := renderer.fill.Size().Width; got != width/4 {
			t.Errorf("width %v: fill width = %v, want %v", width, got, width/4)
		}
		if got := renderer.track.Size().Width; got != width {
			t.Errorf("track width = %v, want %v", got, width)
		}
	}
	bar.available = false
	renderer.Layout(fyne.NewSize(200, 20))
	if got := renderer.fill.Size().Width; got != 0 {
		t.Errorf("unavailable fill width = %v, want 0", got)
	}
}
