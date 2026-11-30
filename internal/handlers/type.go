package handlers

import "tasks-api/internal/storage"

type Handler struct {
	Store storage.MemStorage
}
