package task

// DesiredState 只允许从期望运行变为期望停止。
type DesiredState string

const (
	DesiredRunning DesiredState = "Running"
	DesiredStopped DesiredState = "Stopped"
)

// State 是本次执行最后确认的实际状态。
type State string

const (
	Pending   State = "Pending"   // 等待调度
	Scheduled State = "Scheduled" // 已分配节点，尚未开始启动流程
	Starting  State = "Starting"  // 正在拉取镜像、创建或启动容器
	Running   State = "Running"   // 容器已运行
	Completed State = "Completed" // 进程正常退出
	Failed    State = "Failed"    // 调度、启动或执行失败
	Stopped   State = "Stopped"   // 已取消、主动停止或被替换
)
