package main

import (
	"fmt"
	"net/http"
	"tasks-api/internal/handlers"
	"tasks-api/internal/storage"
	"tasks-api/logger"
)

func main() {

	var err error

	logger := logger.NewLogger(".\\log.txt")

	h := handlers.NewHandler(storage.NewStorage(), logger)

	mux := http.NewServeMux()
	mux.HandleFunc("/tasks", h.TasksCollection)
	mux.HandleFunc("GET /tasks/{id}", h.TaskItem)
	mux.HandleFunc("PUT /tasks/{id}", h.TaskItem)
	mux.HandleFunc("DELETE /tasks/{id}", h.TaskItem)

	if err = http.ListenAndServe(":8000", mux); err != nil {
		err = logger.WriteLog(err.Error())
	}

	if err != nil {
		fmt.Printf("Error: %s\n", err.Error())
	}

}
