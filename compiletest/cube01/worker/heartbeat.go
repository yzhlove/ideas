package worker

import (
	"context"
	"errors"
	"log/slog"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"

	"github.com/yzhlove/ideas/compiletest/cube01/common"
)

// heartbeatLoop 进入会话后立即发送一次心跳，随后按固定间隔发送。
func (w *Worker) heartbeatLoop(ctx context.Context, session common.Session, synced *atomic.Bool) error {
	ticker := time.NewTicker(w.config.HeartbeatInterval)
	defer ticker.Stop()
	for {
		if err := w.sendHeartbeat(ctx, session, synced.Load()); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (w *Worker) sendHeartbeat(ctx context.Context, session common.Session, synced bool) error {
	beat := w.buildHeartbeat(ctx, synced)
	req, cancel := context.WithTimeout(ctx, w.config.RequestTimeout)
	defer cancel()
	return w.manager.Heartbeat(req, session, beat)
}

func (w *Worker) buildHeartbeat(ctx context.Context, synced bool) common.Heartbeat {
	m, memErr := mem.VirtualMemoryWithContext(ctx)
	d, diskErr := disk.UsageWithContext(ctx, w.config.DataDir)
	usage, cpuErr := cpu.PercentWithContext(ctx, 100*time.Millisecond, false)
	if err := errors.Join(memErr, diskErr, cpuErr); err != nil || len(usage) == 0 {
		slog.Warn("worker: cannot collect resources", "error", err)
		return common.Heartbeat{Reason: "StatsUnavailable"}
	}
	cores := float64(runtime.NumCPU())
	beat := common.Heartbeat{
		Ready:    synced,
		Capacity: common.Resources{CPU: cores, Memory: m.Total, Disk: d.Total},
		Usage:    common.Resources{CPU: cores * usage[0] / 100, Memory: m.Used, Disk: d.Used},
	}
	if !synced {
		beat.Reason = "SyncingTasks"
	}
	return beat
}
