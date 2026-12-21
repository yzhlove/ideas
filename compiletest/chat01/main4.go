package main

/*
import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/yzhlove/ideas/compiletest/chat01/manager"
	"github.com/yzhlove/ideas/compiletest/chat01/task"
	"github.com/yzhlove/ideas/compiletest/chat01/worker"
)

func main() {

	host := os.Getenv("COMPILE_HOST")
	port, err := strconv.Atoi(os.Getenv("COMPILE_PORT"))
	if err != nil {
		panic(err)
	}

	w := worker.NewWorker("test-compile-test")
	api := worker.Api{
		Address: host,
		Port:    port,
		Worker:  w,
	}
	go runTasks(w)
	go w.CollectStats()
	go api.Start()

	workers := []string{fmt.Sprintf("%s:%d", host, port)}
	m := manager.NewManager(workers)

	fmt.Println("starting main4 version is running... ")

	for i := 0; i < 3; i++ {
		t := task.Task{
			ID:    uuid.New(),
			Name:  fmt.Sprintf("name-%d", i),
			State: task.Scheduled,
			Image: "strm/helloworld-http",
		}
		te := task.TaskEvent{
			ID:    uuid.New(),
			State: task.Running,
			Task:  t,
		}
		m.AddTask(te)
		m.SendWork()
	}

	go func() {
		for {
			fmt.Println("[Manager] Update task by workers ", len(m.Workers))
			m.UpdateTasks()
			time.Sleep(15 * time.Second)
		}
	}()

	for {
		for _, t := range m.TaskDB {
			fmt.Println("[Manager] Task id: ", t.ID, t.State)
			time.Sleep(15 * time.Second)
		}
	}
}

func runTasks(w *worker.Worker) {
	for {
		if w.Queue.Len() != 0 {
			res := w.RunTask()
			if res.Error != nil {
				log.Println("runTasks is error: ", res.Error)
			}
		} else {
			log.Println("runTasks queue is empty")
		}
		log.Println("sleep 10s ")
		time.Sleep(10 * time.Second)
	}
}
*/
