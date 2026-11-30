package main

import (
	"net/http"
)

func main() {

	// http.HandleFunc("/tasks", handlers.GetTasks)
	// http.HandleFunc("/tasks", handlers.CreateTask)

	http.ListenAndServe(":8000", nil)

}
