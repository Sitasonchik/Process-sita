package gui

import (
	"context"
	"fmt"
	"image/color"
	"time"

	"process-sita/internal/monitoring"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

var (
	background = color.NRGBA{R: 16, G: 20, B: 24, A: 255}
	foreground = color.NRGBA{R: 220, G: 230, B: 220, A: 255}
	green      = color.NRGBA{R: 100, G: 220, B: 110, A: 255}
	yellow     = color.NRGBA{R: 240, G: 205, B: 80, A: 255}
	red        = color.NRGBA{R: 245, G: 100, B: 100, A: 255}
	cyan       = color.NRGBA{R: 90, G: 210, B: 220, A: 255}
)

func terminalText(text string, c color.Color) *canvas.Text {
	label := canvas.NewText(text, c)
	label.TextStyle = fyne.TextStyle{Monospace: true}
	label.TextSize = 14
	return label
}

func separator() *canvas.Rectangle {
	line := canvas.NewRectangle(cyan)
	line.SetMinSize(fyne.NewSize(1, 1))
	return line
}

// NewWindow creates the monitor and starts collecting statistics in the background.
func NewWindow(a fyne.App) fyne.Window {
	w := a.NewWindow("System Monitor")
	w.Resize(fyne.NewSize(760, 520))

	header := terminalText(" SYSTEM MONITOR  /  HTOP STYLE", cyan)
	header.TextStyle.Bold = true
	cpuTitle := terminalText("CPU / LOGICAL PROCESSORS", foreground)
	cpuGrid := container.NewGridWithColumns(2)
	cpuMessage := terminalText("Waiting for data…", yellow)
	cpuSection := container.NewVBox(cpuTitle, cpuMessage, cpuGrid)
	var cpuMeters []*meterRow

	memoryMeter := newMeterRow("MEM   ")
	memoryDetail := terminalText("Waiting for data…", foreground)
	gpuMeter := newMeterRow("GPU   ")
	gpuDetail := terminalText("Waiting for data…", foreground)
	status := terminalText("Collecting statistics…", cyan)
	processes, processPanel := newProcessView(w)
	content := container.NewVBox(
		header,
		separator(),
		cpuSection,
		separator(),
		memoryMeter.object, memoryDetail,
		gpuMeter.object, gpuDetail,
		separator(),
		status,
		separator(),
	)
	layout := container.NewBorder(content, nil, nil, nil, processPanel)

	w.SetContent(container.NewStack(canvas.NewRectangle(background), container.NewPadded(layout)))

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	w.SetOnClosed(func() {
		cancel()
		close(done)
	})
	go func() {
		for {
			var stats monitoring.PcStats
			var ps monitoring.ProcStatistic
			processErr := ps.GetProcData(ctx)
			stats.GetStat()
			select {
			case <-done:
				return
			default:
			}
			fyne.Do(func() {
				processes.update(ps, processErr)
				// A machine can gain or lose logical CPUs while the monitor is running.
				coresChanged := len(cpuMeters) != len(stats.CpuStat)
				if coresChanged {
					cpuGrid.RemoveAll()
					cpuMeters = make([]*meterRow, len(stats.CpuStat))
					for i := range cpuMeters {
						cpuMeters[i] = newMeterRow(fmt.Sprintf("CPU%-3d", i))
						cpuGrid.Add(cpuMeters[i].object)
					}
				}
				if len(cpuMeters) == 0 {
					cpuMessage.Text = "CPU data unavailable"
					cpuMessage.Show()
				} else {
					cpuMessage.Hide()
					for i, value := range stats.CpuStat {
						cpuMeters[i].set(value, true)
					}
				}
				if coresChanged {
					layout.Refresh()
				}
				if stats.Vm != nil {
					const gib = 1024 * 1024 * 1024
					memoryMeter.set(stats.Vm.UsedPercent, true)
					memoryDetail.Text = fmt.Sprintf("       %.1f / %.1f GiB", float64(stats.Vm.Used)/gib, float64(stats.Vm.Total)/gib)
				} else {
					memoryMeter.set(0, false)
					memoryDetail.Text = "       Memory data unavailable"
				}

				memoryDetail.Refresh()
				if stats.GpuAvailable {
					gpuMeter.set(stats.GpuStat, true)
					gpuDetail.Text = "       GPU utilization"
				} else {
					gpuMeter.set(0, false)
					gpuDetail.Text = "       GPU data unavailable for this device"
				}

				gpuDetail.Refresh()
				if stats.IsGood {
					status.Text = "Updated: " + time.Now().Format("15:04:05")
				} else {
					status.Text = "Failed to collect some statistics"
				}
				status.Refresh()
			})
			select {
			case <-done:
				return
			case <-time.After(time.Second):
			}
		}
	}()
	return w
}
