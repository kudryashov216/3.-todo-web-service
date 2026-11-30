package main

import (
	"net/http"
	"tasks-api/internal/handlers"
	"tasks-api/internal/storage"
)

func main() {

	h := handlers.NewHandler(storage.NewStorage())

	http.HandleFunc("/tasks", h.TasksCollection)
	http.HandleFunc("/tasks/", h.TaskItem)

	http.ListenAndServe(":8000", nil)

}
