package main

import (
	"fmt"
	"log"
	"rest-api/http"
	"rest-api/todo"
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

	err := server.Start()
	if err != nil {
		log.Fatal("Cannot start server: ", err)
	}
}
