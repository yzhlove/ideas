package worker

import (
	"fmt"

	"github.com/golang-collections/collections/queue"
	"github.com/google/uuid"
	"github.com/yzhlove/ideas/compiletest/chat01/task"
)

// Worker 接受来自 manager的任务，运行任务
type Worker struct {
	Name      string
	Queue     queue.Queue
	DB        map[uuid.UUID]*task.Task
	TaskCount int
}

func (w *Worker) RunTask() {
	fmt.Println("RunTask Worker ", w.Name)
}

func (w *Worker) StartTask() {
	fmt.Println("StartTask Worker ", w.Name)
}

func (w *Worker) StopTask() {
	fmt.Println("StopTask Worker ", w.Name)
}

func (w *Worker) CollectStats() {
	fmt.Println("CollectStats Worker ", w.Name)
}
