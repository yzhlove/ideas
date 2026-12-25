package task

import "time"

// Task 表示一次独立的执行尝试。创建后 Meta 和 Spec 固定，
// Manager 的执行意图与最后确认的实际状态分别记录。
type Task struct {
	meta         Meta
	spec         Spec
	desiredState DesiredState
	status       Status
}

type Meta struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"` // 可空、可重复，仅用于展示和筛选
	CreatedAt time.Time `json:"created_at"`
}

// Spec 描述本次执行的启动配置。更改配置需要创建新的 Task。
type Spec struct {
	Image     string        `json:"image"`
	Command   string        `json:"command"`
	Args      []string      `json:"args"`
	Env       []string      `json:"env"`
	Resources Resources     `json:"resources"`
	Ports     []PortMapping `json:"ports"`
	Mounts    []Mount       `json:"mounts"`
}

// Resources 区分调度时的申请量和运行时的上限。CPU 单位为核，内存单位为字节。
type Resources struct {
	CPURequest    float64 `json:"cpu_request"`
	CPULimit      float64 `json:"cpu_limit"`
	MemoryRequest int64   `json:"memory_request"`
	MemoryLimit   int64   `json:"memory_limit"`
}

type PortMapping struct {
	HostIP        string `json:"host_ip,omitempty"`
	HostPort      uint16 `json:"host_port"`
	ContainerPort uint16 `json:"container_port"`
	Protocol      string `json:"protocol"`
}

type Mount struct {
	Source   string `json:"source"`
	Target   string `json:"target"`
	ReadOnly bool   `json:"read_only"`
}

type Status struct {
	State       State     `json:"state"`
	NodeID      string    `json:"node_id,omitempty"`
	ContainerID string    `json:"container_id,omitempty"`
	ImageID     string    `json:"image_id,omitempty"`
	ScheduledAt time.Time `json:"scheduled_at,omitzero"`
	StartedAt   time.Time `json:"started_at,omitzero"`
	FinishedAt  time.Time `json:"finished_at,omitzero"`
	ExitCode    *int      `json:"exit_code,omitempty"` // 未取得退出码时为 nil，正常退出时为 0
	Reason      string    `json:"reason,omitempty"`
	Message     string    `json:"message,omitempty"`
}

type taskJSON struct {
	Meta         Meta         `json:"meta"`
	Spec         Spec         `json:"spec"`
	DesiredState DesiredState `json:"desired_state"`
	Status       statusJSON   `json:"status"`
}

type statusJSON struct {
	Status
	WorkerID string `json:"worker_id,omitempty"` // 仅用于读取旧版快照
}
