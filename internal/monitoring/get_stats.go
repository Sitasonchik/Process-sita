package monitoring

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
)

type PcStats struct {
	CpuStat      []float64
	GpuStat      float64
	GpuAvailable bool
	Vm           *mem.VirtualMemoryStat
	IsGood       bool
}

const (
	path = "/sys/class/drm/card1/device/gpu_busy_percent"
)

func (ps *PcStats) GetStat() {
	ps.IsGood = true
	var err error
	ps.CpuStat, err = cpu.Percent(500*time.Millisecond, true)
	if err != nil || len(ps.CpuStat) <= 0 {
		ps.IsGood = false
	}

	ps.Vm, err = mem.VirtualMemory()
	if err != nil {
		ps.IsGood = false
	}

	gpust, err := os.ReadFile(path)
	ps.GpuAvailable = false
	if err == nil {
		gpu, parseErr := strconv.ParseFloat(strings.TrimSpace(string(gpust)), 64)
		if parseErr == nil {
			ps.GpuStat = gpu
			ps.GpuAvailable = true
		}
	}
}
