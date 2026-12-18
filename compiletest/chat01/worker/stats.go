package worker

import (
	"errors"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
)

type Stats struct {
	MemStats  *mem.VirtualMemoryStat // 内存
	DiskStats *disk.UsageStat        // 磁盘
	CPUStats  float64                // cpu
	LoadStats *load.AvgStat          // 负载
	TaskCount int
}

func GetStats() (*Stats, error) {
	m, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}
	d, err := disk.Usage("/")
	if err != nil {
		return nil, err
	}
	u, err := cpu.Percent(0, false)
	if err != nil {
		return nil, err
	}
	if len(u) == 0 {
		return nil, errors.New("no cpu info")
	}
	l, err := load.Avg()
	if err != nil {
		return nil, err
	}

	return &Stats{
		MemStats:  m,
		DiskStats: d,
		CPUStats:  u[0],
		LoadStats: l,
	}, nil
}
