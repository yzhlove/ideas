// Package runtime 定义 Worker 与容器运行时之间的接口。
package runtime

import (
	"context"
	"io"
)

// TaskIDLabel 是受管容器关联编排任务的标签键。
const TaskIDLabel = "cube.task.id"

type ContainerState string

const (
	ContainerCreated ContainerState = "created"
	ContainerRunning ContainerState = "running"
	ContainerExited  ContainerState = "exited"
)

type PullPolicy string

const (
	PullIfNotPresent PullPolicy = "IfNotPresent" // 本地镜像不可用时拉取
	PullAlways       PullPolicy = "Always"       // 每次准备都拉取，同时请求仍可共享
	PullNever        PullPolicy = "Never"        // 仅使用本地镜像
)

// ImageService 面向同一镜像存储和目标平台，接收标准化的镜像引用。
// 实现需支持并发调用并响应 ctx 取消。
type ImageService interface {
	// ImageReady 检查镜像是否可用于创建容器。缺失时返回 false, nil，查询失败时返回错误。
	ImageReady(ctx context.Context, image string) (bool, error)
	// ImagePull 等待拉取及必要的解包完成，镜像可用后才返回 nil。
	ImagePull(ctx context.Context, image string) error
}

// Runtime 的实现应支持不同容器的并发操作，响应 ctx 取消，
// 并将底层错误转换为本包中可用 errors.Is 判断的错误。
type Runtime interface {
	// List 返回全部受管容器，包括已退出的容器。查询不完整时必须返回错误。
	List(ctx context.Context) ([]Container, error)

	// Create 准备镜像并创建与 TaskID 关联的容器，不启动、不自动重启或删除。
	// 重试时应核对归属，避免为同一任务重复创建容器。
	Create(ctx context.Context, opts CreateOptions) error

	// Start 仅启动尚未执行过的容器。已退出时返回 ErrContainerAlreadyExited。
	Start(ctx context.Context, containerID string) error

	// Stop 仅在主动停止成功后返回 nil。已自行退出时返回 ErrContainerAlreadyExited。
	Stop(ctx context.Context, containerID string) error

	// Remove 不强制删除运行中的容器，也不删除关联的数据卷。容器已不存在视为成功。
	Remove(ctx context.Context, containerID string) error

	// Log 返回已去除底层协议帧的日志流。调用方负责 Close，
	// 取消 ctx 或关闭流均应结束跟随并释放资源。
	Log(ctx context.Context, containerID string, opts LogOptions) (io.ReadCloser, error)
}
