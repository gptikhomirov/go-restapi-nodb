package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"rest-api/http"
	"rest-api/todo"
	"syscall"
)

func spawnTasks(list *todo.List) {
	const count = 1

	for v := range count {
		title := fmt.Sprint("Task ", v)
		description := fmt.Sprint("Desc of task ", v)
		task := todo.NewTask(title, description)
		//fmt.Println("task created: ", task)

		err := list.AddTask(task)
		log.Printf("Err: ", err, " TASK:", task)
		if err != nil {
			fmt.Println("Cannot add task")
		}
	}
}

func main() {
	todoList := todo.NewList()
	spawnTasks(todoList)

	handlers := http.NewHandlers(todoList)
	server := http.NewServer(handlers)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	err := server.Start(ctx)
	if err != nil {
		log.Fatal("Cannot start server: ", err)
	}
}
