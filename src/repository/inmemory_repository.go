package repository

import "github.com/google/uuid"

type InMemoryTodoRepository struct {
	TodoList map[uuid.UUID]Todo
}

type Todo struct {
	Text      string
	Completed bool
}

// Mapa <Id(uuid.UUID), V: Todo>
// Mapa <K: , V: {text, enabled} >

// Toggle /* Retorna o estado atual e true se trocado com suceso, se res é false então enabled é false.
func (i *InMemoryTodoRepository) Toggle(id uuid.UUID) (enabled bool, res bool) {
	if todo, ok := i.TodoList[id]; ok {
		todo.Completed = !todo.Completed
		i.TodoList[id] = todo
		return todo.Completed, true
	}
	return false, false
}

// Add /* Se ja ta na lista retorna false, do contrario true
func (i *InMemoryTodoRepository) Add(text string) (id uuid.UUID, res bool) {
	todo := Todo{text, false}
	for _, target := range i.TodoList {
		if target.Text == text {
			return uuid.UUID{}, false
		}
	}
	generatedId := uuid.New()
	i.TodoList[generatedId] = todo
	return generatedId, true
}

// Pop /* Retornar true se tiver na lista do contrario false
func (i *InMemoryTodoRepository) Pop(id uuid.UUID) (target Todo, res bool) {
	if val, ok := i.TodoList[id]; ok {
		todo := val
		delete(i.TodoList, id)
		return todo, true
	}
	return Todo{}, false
}

func (i *InMemoryTodoRepository) Get() map[uuid.UUID]Todo {
	return i.TodoList
}
