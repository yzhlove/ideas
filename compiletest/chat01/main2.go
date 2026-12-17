package main

/*
import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/yzhlove/ideas/compiletest/chat01/task"
	"github.com/yzhlove/ideas/compiletest/chat01/worker"
)

func main() {

	w := worker.NewWorker("test-example-1")
	t := task.Task{
		ID:    uuid.New(),
		Name:  "test-container-1",
		State: task.Scheduled,
		Image: "strm/helloworld-http",
	}
	fmt.Println("start task ...")

	w.AddTask(t)
	res := w.RunTask()
	if res.Error != nil {
		panic(res.Error)
	}

	t.ContainerID = res.ContainerID
	fmt.Println("task is running ...", t.ID, t.ContainerID)
	fmt.Println("sleep time 30s ...")
	time.Sleep(30 * time.Second)

	fmt.Println("stop task ....", t.ID, t.ContainerID)
	t.State = task.Completed
	w.AddTask(t)
	res = w.RunTask()
	if res.Error != nil {
		panic(res.Error)
	}
}
*/
