package repository

import "github.com/google/uuid"

type ITodoRepository interface {
	// parece q go nao tem um implements da vida, os metodos tem tudo que dar match nas impl. que eu fazer pra considerar que "implementa"
	Toggle(userId uuid.UUID, taskId uuid.UUID) (enabled bool, res bool)
	Add(userId uuid.UUID, text string) (taskId uuid.UUID, res bool)
	Pop(userId uuid.UUID, taskId uuid.UUID) (target Todo, res bool)
	Get() map[uuid.UUID][]Todo
}
