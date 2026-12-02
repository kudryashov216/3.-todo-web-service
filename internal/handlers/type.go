package handlers

import (
	"tasks-api/internal/intlogger"
	"tasks-api/internal/storage"
)

type Handler struct {
	Store  storage.MemStorage
	Logger intlogger.Logger
}
