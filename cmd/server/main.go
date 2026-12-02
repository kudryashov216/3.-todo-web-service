package main

import (
	"net/http"
	"tasks-api/internal/handlers"
	"tasks-api/internal/storage"
	"tasks-api/logger"
)

func main() {

	logger := logger.NewLogger(".\\log.txt")
	defer logger.CloseLog()

	h := handlers.NewHandler(storage.NewStorage(), logger)

	mux := http.NewServeMux()
	mux.HandleFunc("/tasks", h.TasksCollection)
	mux.HandleFunc("/tasks/", h.TaskItem)

	http.ListenAndServe(":8000", mux)

}
