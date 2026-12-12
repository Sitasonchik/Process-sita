package gui

import (
	"fmt"

	"process-sita/internal/monitoring"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// processView owns the displayed snapshot. Access it only on Fyne's UI goroutine.
type processView struct {
	items         []monitoring.ProcessInfo
	all           monitoring.ProcStatistic
	search        *widget.Entry
	list          *widget.List
	status        *widget.Label
	window        fyne.Window
	selected      *monitoring.ProcessInfo
	selectedIndex int
	kill          *widget.Button
	toggle        *widget.Button
}

func newProcessView(window fyne.Window) (*processView, fyne.CanvasObject) {
	view := &processView{window: window, status: widget.NewLabel("Loading processes…")}
	view.list = widget.NewList(
		func() int { return len(view.items) },
		func() fyne.CanvasObject {
			return widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
		},
		func(id widget.ListItemID, object fyne.CanvasObject) {
			p := view.items[id]
			object.(*widget.Label).SetText(fmt.Sprintf("%7d  %7.1f%%  %6.1f%%  %s", p.PID, p.CPUUsage, p.MemoryUsage, p.Name))
		},
	)
	view.list.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(view.items) {
			return
		}
		p := view.items[id]
		view.selected = &p
		view.selectedIndex = id
		view.updateButtons()
	}
	view.list.OnUnselected = func(widget.ListItemID) {
		view.selected = nil
		view.updateButtons()
	}
	view.kill = widget.NewButton("Kill", func() {
		if view.selected == nil {
			return
		}
		p := *view.selected
		dialog.ShowConfirm("Kill process?", fmt.Sprintf("Force kill %s (PID %d)? Unsaved data may be lost.", p.Name, p.PID), func(confirmed bool) {
			if confirmed {
				view.runAction(p, true)
			}
		}, view.window)
	})
	view.toggle = widget.NewButton("Freeze / Resume", func() {
		if view.selected != nil {
			view.runAction(*view.selected, false)
		}
	})
	view.updateButtons()
	view.search = widget.NewEntry()
	view.search.SetPlaceHolder("Search processes by name…")
	view.search.OnChanged = func(string) { view.applyFilter() }
	header := widget.NewLabelWithStyle("    PID  CPU AVG     MEM  NAME", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true, Bold: true})
	panel := container.NewBorder(container.NewVBox(view.search, header, view.status), container.NewHBox(view.toggle, view.kill), nil, nil, view.list)
	return view, panel
}

func (v *processView) updateButtons() {
	if v.selected == nil || v.selected.CreateTime == 0 {
		v.kill.Disable()
		v.toggle.Disable()
		v.toggle.SetText("Freeze / Resume")
		return
	}
	v.kill.Enable()
	if !v.selected.StatusKnown {
		v.toggle.Disable()
		v.toggle.SetText("Freeze / Resume")
	} else if v.selected.IsFreeze {
		v.toggle.SetText("Resume")
		v.toggle.Enable()
	} else {
		v.toggle.SetText("Freeze")
		v.toggle.Enable()
	}
}

func (v *processView) runAction(p monitoring.ProcessInfo, kill bool) {
	go func() {
		var err error
		if kill {
			err = p.KillProcess()
		} else {
			err = p.FreezeResumeProcess()
		}
		fyne.Do(func() {
			if err != nil {
				dialog.ShowError(err, v.window)
			} else {
				v.status.SetText(fmt.Sprintf("Signal sent to %s (PID %d)", p.Name, p.PID))
			}
		})
	}()
}
func (v *processView) update(stats monitoring.ProcStatistic, err error) {
	if err != nil {
		v.status.SetText("Could not load processes: " + err.Error())
		v.selected = nil
		v.list.UnselectAll()
		v.updateButtons()
		return
	}
	v.all = stats
	v.applyFilter()
}

func (v *processView) applyFilter() {
	filtered := v.all.SearchProcess(v.search.Text)
	items := filtered.Processes()
	selected := v.selected
	v.items = items
	if selected != nil {
		oldIndex := v.selectedIndex
		v.selected = nil
		for i := range items {
			if items[i].PID == selected.PID && items[i].CreateTime != 0 && items[i].CreateTime == selected.CreateTime {
				if i == oldIndex {
					p := items[i]
					v.selected = &p
				} else {
					v.list.Select(i)
				}
				break
			}
		}
		if v.selected == nil {
			v.list.UnselectAll()
		}
		v.updateButtons()
	}
	v.status.SetText(fmt.Sprintf("%d / %d processes · CPU AVG is lifetime average", len(items), len(v.all.Processes())))
	v.list.Refresh()
}
