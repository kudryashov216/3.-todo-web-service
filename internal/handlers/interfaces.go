package handlers

import "net/http"

type Handlers interface {
	TasksCollection(rw http.ResponseWriter, r *http.Request)
	TaskItem(rw http.ResponseWriter, r *http.Request)
}
