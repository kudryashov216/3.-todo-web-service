package handlers

import (
	"net/http"
	"tasks-api/internal/storage"
)

func NewHandler(storage storage.MemStorage) Handlers {

	return &Handler{Store: storage}

}

func (h *Handler) TasksCollection(rw http.ResponseWriter, r *http.Request) {

	rw.Write([]byte("Hello1"))

}

func (h *Handler) TaskItem(rw http.ResponseWriter, r *http.Request) {

	rw.Write([]byte("Hello2"))

}
