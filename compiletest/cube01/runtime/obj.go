package runtime

import (
	"time"

	"golang.org/x/sync/semaphore"
	"golang.org/x/sync/singleflight"
)

type ImageManagerConfig struct {
	PullPolicy         PullPolicy    // 默认 PullIfNotPresent
	PullTimeout        time.Duration // 单次共享操作的总超时，包含检查和排队，默认 5 分钟
	MaxConcurrentPulls int           // 同时拉取的镜像数，0 表示不限制
}

// ImageManager 由运行时实例持有。不同存储、命名空间或平台应使用独立实例。
type ImageManager struct {
	config    ImageManagerConfig
	service   ImageService
	inFlight  singleflight.Group
	pullSlots *semaphore.Weighted
}

// Container 是运行时观测到的容器快照。
type Container struct {
	ID       string
	TaskID   string
	ImageID  string // 容器实际使用的镜像 ID
	State    ContainerState
	ExitCode int // 仅在 ContainerExited 时有效
}

// CreateOptions 仅包含创建容器所需的执行参数，资源申请量由调度器处理。
type CreateOptions struct {
	TaskID      string
	Image       string
	Command     string // 启动程序，留空时使用镜像默认入口
	Args        []string
	Env         []string
	CPULimit    float64 // 核
	MemoryLimit int64   // 字节
	Ports       []PortMapping
	Mounts      []Mount
}

type PortMapping struct {
	HostIP        string // 留空时只绑定本机回环地址
	HostPort      uint16
	ContainerPort uint16
	Protocol      string
}

type Mount struct {
	Source   string
	Target   string
	ReadOnly bool
}

// LogOptions 的零值读取现有的全部标准输出和标准错误，读完即结束。
type LogOptions struct {
	Stdout     bool // Stdout 和 Stderr 都为 false 时合并两者
	Stderr     bool
	Tail       *int      // nil 读取全部历史，0 跳过历史，正数取最后 N 行
	Since      time.Time // 零值表示不限制起始时间
	Until      time.Time // 零值表示不限制结束时间
	Timestamps bool
	Follow     bool // 读完历史后继续接收新日志
}
