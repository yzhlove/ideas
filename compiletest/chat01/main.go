package main

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-collections/collections/queue"
	"github.com/google/uuid"
	"github.com/moby/moby/client"
	"github.com/yzhlove/ideas/compiletest/chat01/manager"
	"github.com/yzhlove/ideas/compiletest/chat01/node"
	"github.com/yzhlove/ideas/compiletest/chat01/task"
	"github.com/yzhlove/ideas/compiletest/chat01/worker"
)

func main() {
	// 模拟运行顺序

	// 任务
	t := task.Task{
		ID:     uuid.New(),
		Name:   "TestTask-1",
		State:  task.Pending,
		Image:  "Docker-Image-1",
		Memory: 1024,
		Disk:   1,
	}

	te := task.TaskEvent{
		ID:        uuid.New(),
		State:     task.Pending,
		Timestamp: time.Now(),
		Task:      t,
	}

	fmt.Printf("Take: %#v \n", t)
	fmt.Printf("TakeEvent: %#v \n", te)

	// 工作节点 Worker
	w := worker.Worker{
		Name:  "Worker-1",
		Queue: *queue.New(),
		DB:    make(map[uuid.UUID]*task.Task),
	}
	fmt.Printf("Worker: %#v \n", w)
	w.CollectStats()
	w.RunTask()
	w.StartTask()
	w.StopTask()

	// 管理器
	m := manager.Manager{
		Pending: *queue.New(),
		TaskDB:  make(map[string]*task.Task),
		EventDB: make(map[string][]*task.Task),
		Workers: []string{w.Name},
	}
	fmt.Printf("Manager: %#v \n", m)
	m.SelectWorker()
	m.UpdateTasks()
	m.SendWorker()

	// 节点
	n := node.Node{
		Name:   "TestNode-1",
		IP:     "127.0.0.1",
		Cores:  4,
		Memory: 1024,
		Disk:   25,
	}
	fmt.Printf("Node: %#v \n", n)

	fmt.Printf("create a test container\n")
	doTask, doRes := createContainer()
	if doRes == nil {
		fmt.Printf("createContainer result is Nil \n")
		os.Exit(1)
	}
	if doRes.Error != nil {
		fmt.Printf("createContainer() failed: %v\n", doRes.Error)
		os.Exit(1)
	}

	time.Sleep(time.Second * 5)
	fmt.Printf("stop container\n")
	_ = stopContainer(doTask, doRes.ContainerID)
}

func createContainer() (*task.Docker, *task.DockerResult) {
	c := task.Config{
		Name:  "test-started-container-1",
		Image: "docker.io/library/nginx:stable-alpine",
		Env:   []string{},
	}

	cc, err := client.New(client.FromEnv, client.WithUserAgent("test-docker-app-1"))
	if err != nil {
		panic(err)
	}

	d := task.Docker{
		Client: cc,
		Config: c,
	}
	res := d.Run()
	if res.Error != nil {
		fmt.Println(res.Error)
		return nil, nil
	}

	fmt.Printf("Docker container: %#v \n", d)
	return &d, &res
}

func stopContainer(d *task.Docker, id string) *task.DockerResult {
	res := d.Stop(id)
	if res.Error != nil {
		fmt.Println(res.Error)
		return nil
	}
	fmt.Printf("Docker container: %#v \n", d)
	return &res
}
