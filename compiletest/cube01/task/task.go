package task

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// IsTerminal 为真时，即使仍期望运行，也不能再次执行该 Task。
func (s State) IsTerminal() bool {
	return s == Completed || s == Failed || s == Stopped
}

func (s State) isActive() bool {
	return s == Pending || s == Scheduled || s == Starting || s == Running
}

// New 创建一个待调度的 Task。同名、同规格的多次执行各自拥有独立的 ID。
func New(name string, spec Spec) (*Task, error) {
	if strings.TrimSpace(spec.Image) == "" {
		return nil, ErrImageRequired
	}
	r := spec.Resources
	if math.IsNaN(r.CPURequest) || math.IsInf(r.CPURequest, 0) || r.CPURequest < 0 ||
		math.IsNaN(r.CPULimit) || math.IsInf(r.CPULimit, 0) || r.CPULimit < 0 ||
		r.MemoryRequest < 0 || r.MemoryLimit < 0 ||
		(r.CPULimit > 0 && r.CPURequest > r.CPULimit) ||
		(r.MemoryLimit > 0 && r.MemoryRequest > r.MemoryLimit) {
		return nil, ErrInvalidResources
	}
	return &Task{
		meta:         Meta{ID: uuid.NewString(), Name: name, CreatedAt: time.Now().UTC()},
		spec:         spec.clone(),
		desiredState: DesiredRunning,
		status:       Status{State: Pending},
	}, nil
}

// 创建和读取时都复制切片，避免调用方通过共享的底层数组改写执行规格。
func (s Spec) clone() Spec {
	s.Args = slices.Clone(s.Args)
	s.Env = slices.Clone(s.Env)
	s.Ports = slices.Clone(s.Ports)
	s.Mounts = slices.Clone(s.Mounts)
	return s
}

func (t *Task) Meta() Meta                 { return t.meta }
func (t *Task) Spec() Spec                 { return t.spec.clone() }
func (t *Task) DesiredState() DesiredState { return t.desiredState }

func (t *Task) Status() Status {
	s := t.status
	if s.ExitCode != nil {
		code := *s.ExitCode
		s.ExitCode = &code
	}
	return s
}

// RequestStop 只记录停止意图。Worker 离线时也可以请求，重复请求不改变状态。
func (t *Task) RequestStop() error {
	if t.desiredState == DesiredStopped {
		return nil
	}
	if !t.status.State.isActive() {
		return fmt.Errorf("task: cannot request stop from %s", t.status.State)
	}
	t.desiredState = DesiredStopped
	return nil
}

// IsStopping 表示已请求停止，但尚未确认执行结果。
func (t *Task) IsStopping() bool {
	return t.desiredState == DesiredStopped && !t.status.State.IsTerminal()
}

// MarkScheduled 记录本次执行分配到的节点。
func (t *Task) MarkScheduled(nodeID string) error {
	if t.status.State != Pending || t.desiredState != DesiredRunning {
		return fmt.Errorf("task: cannot schedule from %s (desired %s)", t.status.State, t.desiredState)
	}
	if strings.TrimSpace(nodeID) == "" {
		return ErrNodeIDRequired
	}
	t.status.State = Scheduled
	t.status.NodeID = nodeID
	t.status.ScheduledAt = time.Now().UTC()
	return nil
}

// MarkStarting 在 Worker 开始准备容器时调用，此时进程还未启动。
func (t *Task) MarkStarting() error {
	if t.status.State != Scheduled || t.desiredState != DesiredRunning {
		return fmt.Errorf("task: cannot begin startup from %s (desired %s)", t.status.State, t.desiredState)
	}
	t.status.State = Starting
	return nil
}

// MarkRunning 记录已发生的启动。迟到的运行上报不会撤销停止请求。
func (t *Task) MarkRunning(containerID string) error {
	if t.status.State != Starting {
		return fmt.Errorf("task: cannot mark running from %s", t.status.State)
	}
	if strings.TrimSpace(containerID) == "" {
		return ErrContainerIDRequired
	}
	t.status.State = Running
	t.status.ContainerID = containerID
	t.status.StartedAt = time.Now().UTC()
	return nil
}

// MarkExited 记录进程自行退出的结果，即使已请求停止或错过了 Running 上报。
func (t *Task) MarkExited(exitCode int) error {
	if t.status.State != Starting && t.status.State != Running {
		return fmt.Errorf("task: cannot exit from %s", t.status.State)
	}
	t.status.State = Completed
	if exitCode != 0 {
		t.status.State = Failed
		t.status.Reason = "ProcessExited"
	}
	t.status.ExitCode = &exitCode
	t.status.FinishedAt = time.Now().UTC()
	return nil
}

// MarkFailed 记录没有进程退出码的失败，例如镜像拉取失败。
func (t *Task) MarkFailed(reason, message string) error {
	return t.finishWithoutExitCode(Failed, reason, message)
}

// MarkStopped 在确认取消或主动停止成功后调用。自然退出应调用 MarkExited。
func (t *Task) MarkStopped(reason, message string) error {
	if t.desiredState != DesiredStopped {
		return ErrStopNotRequested
	}
	return t.finishWithoutExitCode(Stopped, reason, message)
}

func (t *Task) finishWithoutExitCode(state State, reason, message string) error {
	if !t.status.State.isActive() {
		return fmt.Errorf("task: cannot transition from %s to %s", t.status.State, state)
	}
	t.status.State = state
	t.status.Reason = reason
	t.status.Message = message
	t.status.FinishedAt = time.Now().UTC()
	return nil
}

func (t Task) MarshalJSON() ([]byte, error) {
	return json.Marshal(taskJSON{
		Meta:         t.meta,
		Spec:         t.spec,
		DesiredState: t.desiredState,
		Status:       statusJSON{Status: t.status},
	})
}

// UnmarshalJSON 只允许从快照恢复到空 Task，避免覆盖已有的执行身份或回退终态。
func (t *Task) UnmarshalJSON(data []byte) error {
	if t.meta.ID != "" {
		return ErrAlreadyInitialized
	}
	var snapshot taskJSON
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return err
	}
	if strings.TrimSpace(snapshot.Meta.ID) == "" || snapshot.Meta.CreatedAt.IsZero() {
		return ErrIncompleteMetadata
	}
	if strings.TrimSpace(snapshot.Spec.Image) == "" {
		return ErrImageRequired
	}

	status := snapshot.Status.Status
	if !status.State.isActive() && !status.State.IsTerminal() {
		return fmt.Errorf("task: invalid state %q", status.State)
	}
	finished := !status.FinishedAt.IsZero()
	if status.State.IsTerminal() != finished {
		return fmt.Errorf("task: inconsistent finish time for %s", status.State)
	}
	if status.State.isActive() && status.ExitCode != nil {
		return fmt.Errorf("task: unexpected exit code for %s", status.State)
	}
	if status.NodeID == "" {
		status.NodeID = snapshot.Status.WorkerID
	}
	// 旧版没有记录停止意图，只能从已确认的 Stopped 还原。
	if snapshot.DesiredState == "" {
		snapshot.DesiredState = DesiredRunning
		if status.State == Stopped {
			snapshot.DesiredState = DesiredStopped
		}
	}
	if snapshot.DesiredState != DesiredRunning && snapshot.DesiredState != DesiredStopped {
		return fmt.Errorf("task: invalid desired state %q", snapshot.DesiredState)
	}
	if status.State == Stopped && snapshot.DesiredState != DesiredStopped {
		return ErrStoppedTaskCannotRun
	}
	*t = Task{
		meta:         snapshot.Meta,
		spec:         snapshot.Spec,
		desiredState: snapshot.DesiredState,
		status:       status,
	}
	return nil
}
