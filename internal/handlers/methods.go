package handlers

import (
	"net/http"
	"tasks-api/internal/storage"
)

func NewHandler(storage storage.MemStorage) Handlers {

	return &Handler{Store: storage}

}

func (h *Handler) TasksCollection(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) TaskItem(w http.ResponseWriter, r *http.Request) {

}
