package monitoring

import (
	"context"
	"fmt"
	"math"
	"os"
	"slices"

	"github.com/shirou/gopsutil/v4/process"
)

type ProcessInfo struct {
	PID         int32
	Name        string
	CPUUsage    float64
	MemoryUsage float32
	IsFreeze    bool
	CreateTime  int64
	StatusKnown bool
}

type ProcStatistic struct {
	prcses []ProcessInfo
}

func (p *ProcessInfo) checkedProcess() (*process.Process, error) {
	if p.PID <= 1 || p.PID == int32(os.Getpid()) {
		return nil, fmt.Errorf("cannot control the monitor itself or PID %d", p.PID)
	}
	if p.CreateTime == 0 {
		return nil, fmt.Errorf("process identity unavailable; refresh and try again")
	}
	proc, err := process.NewProcess(p.PID)
	if err != nil {
		return nil, err
	}
	created, err := proc.CreateTime()
	if err != nil {
		return nil, err
	}
	if created != p.CreateTime {
		return nil, fmt.Errorf("process PID %d has been reused", p.PID)
	}
	return proc, nil
}

func (p *ProcessInfo) KillProcess() error {
	proc, err := p.checkedProcess()
	if err != nil {
		return err
	}
	return proc.Kill()
}

func (p *ProcessInfo) FreezeResumeProcess() error {
	proc, err := p.checkedProcess()
	if err != nil {
		return err
	}
	status, err := proc.Status()
	if err != nil {
		return err
	}
	if len(status) == 0 {
		return fmt.Errorf("process status unavailable")
	}
	stopped := slices.Contains(status, process.Stop)
	if !p.StatusKnown || stopped != p.IsFreeze {
		return fmt.Errorf("process state changed; select it again")
	}
	if stopped {
		return proc.Resume()
	}
	return proc.Suspend()
}

func (p *ProcStatistic) GetProcData(ctx context.Context) error {
	ps, err := process.ProcessesWithContext(ctx)

	if err != nil {
		return err
	}
	p.prcses = nil

	for _, tmpProc := range ps {
		pid := tmpProc.Pid
		name, err := tmpProc.NameWithContext(ctx)
		if err != nil {
			continue
		}
		cpuUsage, err := tmpProc.CPUPercentWithContext(ctx)
		if err != nil {
			cpuUsage = math.NaN()
		}
		memUsage, err := tmpProc.MemoryPercentWithContext(ctx)
		if err != nil {
			memUsage = float32(math.NaN())
		}
		created, _ := tmpProc.CreateTimeWithContext(ctx)
		status, statusErr := tmpProc.StatusWithContext(ctx)
		n_p := ProcessInfo{PID: pid, Name: name, CPUUsage: cpuUsage, MemoryUsage: memUsage, CreateTime: created, IsFreeze: slices.Contains(status, process.Stop), StatusKnown: statusErr == nil && len(status) > 0}
		p.prcses = append(p.prcses, n_p)
	}
	return ctx.Err()
}

func (p *ProcStatistic) Processes() []ProcessInfo {
	return p.prcses
}
