package storage

import "tasks-api/internal/models"

type MemStorage interface {
	List() []models.Task
	Create(*models.Task) (*models.Task, error)
	Get(id int) (*models.Task, bool)
	Update(id int, task *models.Task) (*models.Task, error)
	Delete(id int) error
	StorageIsBlocked() bool
	GetLastID() int
}
