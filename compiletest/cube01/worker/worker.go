// Package worker 负责单个节点的注册、心跳和容器生命周期。
package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yzhlove/ideas/compiletest/cube01/common"
	"github.com/yzhlove/ideas/compiletest/cube01/runtime"
	"github.com/yzhlove/ideas/compiletest/cube01/task"
)

func New(config Config, manager Manager, rt runtime.Runtime) (*Worker, error) {
	if strings.TrimSpace(config.DataDir) == "" || manager == nil || rt == nil {
		return nil, errors.New("worker: data directory, manager and runtime are required")
	}
	if config.HeartbeatInterval < 0 || config.SyncInterval < 0 || config.RequestTimeout < 0 {
		return nil, errors.New("worker: intervals and timeout cannot be negative")
	}
	if config.HeartbeatInterval == 0 {
		config.HeartbeatInterval = 5 * time.Second
	}
	if config.SyncInterval == 0 {
		config.SyncInterval = 2 * time.Second
	}
	if config.RequestTimeout == 0 {
		config.RequestTimeout = 5 * time.Second
	}
	return &Worker{config: config, manager: manager, runtime: rt}, nil
}

// Run 持续注册和同步。停止 Worker 只结束管理操作，保留业务容器。
func (w *Worker) Run(ctx context.Context) error {
	if !w.running.CompareAndSwap(false, true) {
		return errors.New("worker: already running")
	}
	defer w.running.Store(false)

	reg, err := w.registrationInfo()
	if err != nil {
		return err
	}
	for ctx.Err() == nil {
		session, err := w.register(ctx, reg)
		if err != nil {
			return err
		}
		reg.NodeID = session.NodeID

		err = w.runSession(ctx, session)
		w.waitForRetry(ctx, session.NodeID, err)
	}
	return ctx.Err()
}

// runSession 只管理一次会话。心跳退出时，先取消同步并等待所有任务操作结束。
func (w *Worker) runSession(ctx context.Context, session common.Session) error {
	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer func() {
		cancel()
		wg.Wait()
	}()

	var synced atomic.Bool
	wg.Go(func() { w.syncLoop(ctx, session, &synced) })
	return w.heartbeatLoop(ctx, session, &synced)
}

func (w *Worker) waitForRetry(ctx context.Context, nodeID string, err error) {
	if ctx.Err() != nil {
		return
	}
	slog.Warn("worker: reconnecting to manager", "node_id", nodeID, "error", err)
	select {
	case <-ctx.Done():
	case <-time.After(w.config.SyncInterval):
	}
}

// 只有同步循环读写 active。每个 Task 最多有一个操作在执行，完成后再读取新快照。
func (w *Worker) syncLoop(ctx context.Context, session common.Session, synced *atomic.Bool) {
	active := make(map[string]<-chan error)
	var wg sync.WaitGroup
	defer wg.Wait()
	ticker := time.NewTicker(w.config.SyncInterval)
	defer ticker.Stop()
	for ctx.Err() == nil {
		for id, done := range active {
			select {
			case err := <-done:
				delete(active, id)
				if err != nil {
					synced.Store(false)
					slog.Error("worker: task sync failed", "task_id", id, "error", err)
				}
			default:
			}
		}
		if err := w.syncTasks(ctx, session, active, &wg); err != nil {
			synced.Store(false)
			slog.Error("worker: cannot sync node", "node_id", session.NodeID, "error", err)
		} else if len(active) == 0 {
			synced.Store(true)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w *Worker) syncTasks(ctx context.Context, session common.Session, active map[string]<-chan error, wg *sync.WaitGroup) error {
	req, cancel := context.WithTimeout(ctx, w.config.RequestTimeout)
	defer cancel()
	containers, err := w.runtime.List(req)
	if err != nil {
		return fmt.Errorf("list containers: %w", err)
	}
	local := make(map[string]runtime.Container, len(containers))
	ids := make([]string, 0, len(containers))
	for _, c := range containers {
		if c.TaskID == "" {
			continue
		}
		if _, found := local[c.TaskID]; found || c.ID == "" {
			return fmt.Errorf("ambiguous container for task %s", c.TaskID)
		}
		local[c.TaskID] = c
		ids = append(ids, c.TaskID)
	}
	assignments, err := w.manager.Assignments(req, session, ids)
	if err != nil {
		return fmt.Errorf("get assignments: %w", err)
	}
	for _, a := range assignments {
		id, status := a.Task.Meta().ID, a.Task.Status()
		c, found := local[id]
		delete(local, id)
		if id == "" || status.NodeID != session.NodeID {
			return fmt.Errorf("invalid assignment %q for node %s", id, session.NodeID)
		}
		if _, busy := active[id]; busy {
			continue
		}
		if found && status.ContainerID != "" && status.ContainerID != c.ID {
			return fmt.Errorf("container ID mismatch for task %s", id)
		}
		if status.State.IsTerminal() {
			w.stopped.Delete(id)
			if !found {
				continue
			}
		}
		if status.State == task.Running && c.State == runtime.ContainerRunning && !a.Task.IsStopping() {
			continue
		}
		done := make(chan error, 1)
		active[id] = done
		wg.Go(func() { done <- w.reconcile(ctx, session, a, c) })
	}
	for id, c := range local {
		slog.Error("worker: orphan container", "task_id", id, "container_id", c.ID)
	}
	return nil
}

func (w *Worker) reconcile(ctx context.Context, session common.Session, a common.Assignment, c runtime.Container) error {
	t := &a.Task
	id, state := t.Meta().ID, t.Status().State
	if c.ID != "" && c.State != runtime.ContainerCreated && c.State != runtime.ContainerRunning && c.State != runtime.ContainerExited {
		return fmt.Errorf("%w: unknown container state %q", runtime.ErrUnsupported, c.State)
	}

	stoppedID, stopped := w.stopped.Load(id)
	var err error
	switch {
	case state.IsTerminal():
		// 包括 Manager 已提交终态但上次确认丢失的情况。
		if c.State == runtime.ContainerRunning {
			if err := w.runtime.Stop(ctx, c.ID); err != nil {
				return err
			}
		}
		return w.removeContainer(ctx, c.ID)
	case stopped && stoppedID == c.ID && c.State == runtime.ContainerExited:
		// Stop 成功但上报失败，重试时不能把主动停止误判为自然退出。
		err = t.MarkStopped("UserStopped", "")
	case c.State == runtime.ContainerExited:
		// 已自行退出的容器按退出码结算，即使此时 Manager 也有停止请求。
		err = t.MarkExited(c.ExitCode)
	case t.IsStopping():
		if c.State == runtime.ContainerRunning {
			if err := w.runtime.Stop(ctx, c.ID); err != nil {
				return err
			}
			w.stopped.Store(id, c.ID)
		}
		err = t.MarkStopped("UserStopped", "")
	case state == task.Scheduled && c.ID == "":
		err = t.MarkStarting()
	case c.ID == "" && (state == task.Starting || state == task.Running):
		err = t.MarkFailed("ContainerNotFound", "")
	case state == task.Starting && c.State == runtime.ContainerCreated:
		startErr := w.runtime.Start(ctx, c.ID)
		switch {
		case startErr == nil, errors.Is(startErr, runtime.ErrContainerAlreadyRunning):
			err = t.MarkRunning(c.ID)
		case errors.Is(startErr, runtime.ErrContainerAlreadyExited), errors.Is(startErr, runtime.ErrContainerNotFound):
			// List 后容器状态发生变化，下一轮重新查询退出码或确认容器缺失。
			return nil
		case ctx.Err() != nil, errors.Is(startErr, context.Canceled), errors.Is(startErr, context.DeadlineExceeded),
			errors.Is(startErr, runtime.ErrRuntimeUnavailable):
			return startErr
		default:
			err = t.MarkFailed("ContainerStartFailed", startErr.Error())
		}
	case state == task.Starting && c.State == runtime.ContainerRunning:
		err = t.MarkRunning(c.ID)
	default:
		return fmt.Errorf("unexpected task state %s and container state %q", state, c.State)
	}
	if err != nil {
		return err
	}

	// 先等 Manager 持久化，再创建或删除容器。创建后的下一轮重新读取停止意图。
	status := t.Status()
	if c.ID != "" {
		status.ContainerID = c.ID
	}
	if c.ImageID != "" {
		status.ImageID = c.ImageID
	}
	req, cancel := context.WithTimeout(ctx, w.config.RequestTimeout)
	defer cancel()
	report := common.Report{TaskID: id, Version: a.Version, Status: status}
	if err := w.manager.Report(req, session, report); err != nil {
		return fmt.Errorf("report %s: %w", status.State, err)
	}
	if status.State == task.Starting {
		return w.runtime.Create(ctx, createOptions(t))
	}
	if status.State.IsTerminal() {
		w.stopped.Delete(id)
		if c.ID != "" {
			return w.removeContainer(ctx, c.ID)
		}
	}
	return nil
}
