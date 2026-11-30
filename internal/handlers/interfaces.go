package handlers

import "net/http"

type Handlers interface {
	TasksCollection(w http.ResponseWriter, r *http.Request)
	TaskItem(w http.ResponseWriter, r *http.Request)
}
