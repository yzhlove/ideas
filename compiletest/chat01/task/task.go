package task

import (
	"time"

	"github.com/google/uuid"
	"github.com/moby/moby/api/types/network"
)

type State int

const (
	Pending   State = iota // 待处理
	Scheduled              // 调度中
	Running                // 运行中
	Completed              // 已完成
	Failed                 // 失败
)

// Task 任务结构体,代表了集群上面运行的一个任务
type Task struct {
	ID            uuid.UUID         // 任务唯一ID
	ContainerID   string            // 容器运行时ID
	Name          string            // 任务名称
	State         State             // 任务状态
	Image         string            // 任务使用的镜像名称
	Cpu           float64           // CPU资源
	Memory        int64             // 内存信息
	Disk          int64             // 磁盘信息
	ExposedPort   network.PortSet   // 暴露的端口信息
	PortBinding   map[string]string // 绑定的端口信息
	RestartPolicy string            // 重启策略
	StartTime     time.Time         // 开始时间
	FinishTime    time.Time         // 完成时间
}

type TaskEvent struct {
	ID        uuid.UUID
	State     State
	Timestamp time.Time
	Task      Task
}
