package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/yzhlove/ideas/compiletest/chat01/manager"
	"github.com/yzhlove/ideas/compiletest/chat01/worker"
)

func main() {

	whost := os.Getenv("COMPILE_HOST")
	wport, err := strconv.Atoi(os.Getenv("COMPILE_PORT"))
	if err != nil {
		panic(err)
	}

	mhost := os.Getenv("COMPILE_M_HOST")
	mport, err := strconv.Atoi(os.Getenv("COMPILE_M_PORT"))
	if err != nil {
		panic(err)
	}

	log.Println("Start Worker ...1  ")
	w := worker.NewWorker("test-compile-test")
	wapi := worker.Api{
		Address: whost,
		Port:    wport,
		Worker:  w,
	}
	go w.RunTasks()
	go w.CollectStats()
	go wapi.Start()

	log.Println("Start Manager ...2  ")
	workers := []string{fmt.Sprintf("%s:%d", whost, wport)}
	m := manager.NewManager(workers)
	mapi := manager.Api{
		Address: mhost,
		Port:    mport,
		Manager: m,
	}
	fmt.Println("starting main5 version is running... ")

	go m.ProcessTasks()
	go m.UpdateTasks()
	mapi.Start()
}
