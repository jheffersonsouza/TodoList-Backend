package repository

import "github.com/google/uuid"

type ITodoRepository interface {
	// parece q go nao tem um implements da vida, os metodos tem tudo que dar match nas impl. que eu fazer pra considerar que "implementa"
	Toggle(id uuid.UUID) (enabled bool, res bool)
	Add(text string) (id uuid.UUID, res bool)
	Pop(id uuid.UUID) (target Todo, res bool)
	Get() map[uuid.UUID]Todo
}
