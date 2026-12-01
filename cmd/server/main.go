package main

import (
	"net/http"
	"tasks-api/internal/handlers"
	"tasks-api/internal/storage"
)

func main() {

	h := handlers.NewHandler(storage.NewStorage())

	mux := http.NewServeMux()
	mux.HandleFunc("/tasks", h.TasksCollection)
	mux.HandleFunc("/tasks/", h.TaskItem)

	http.ListenAndServe(":8000", mux)

}
