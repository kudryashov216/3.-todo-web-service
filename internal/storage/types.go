package storage

import "tasks-api/internal/models"

type Storage struct {
	tasks     []models.Task
	isBlocked bool
	lastID    int
}
