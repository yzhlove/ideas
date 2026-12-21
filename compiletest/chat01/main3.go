package main

/*
import (
	"log"
	"os"
	"strconv"
	"time"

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
	api.Start()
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
