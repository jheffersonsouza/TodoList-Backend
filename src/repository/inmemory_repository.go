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
func (i *InMemoryTodoRepository) Toggle(id string) (enabled bool, res bool) {
	parsedId, err := uuid.Parse(id)
	if err != nil {
		return false, false
	}
	if todo, ok := i.TodoList[parsedId]; ok {
		todo.Completed = !todo.Completed
		i.TodoList[parsedId] = todo
		return todo.Completed, true
	}
	return false, false
}

// Add /* Se ja ta na lista retorna false, do contrario true
func (i *InMemoryTodoRepository) Add(text string) (id string, res bool) {
	todo := Todo{text, false}
	for _, target := range i.TodoList {
		if target.Text == text {
			return "", false
		}
	}
	generatedId := uuid.New()
	i.TodoList[generatedId] = todo
	return generatedId.String(), true
}

// Pop /* Retornar true se tiver na lista do contrario false
func (i *InMemoryTodoRepository) Pop(id string) (target Todo, res bool) {
	parsedId, err := uuid.Parse(id)
	if err != nil {
		return Todo{}, false
	}
	if val, ok := i.TodoList[parsedId]; ok {
		todo := val
		delete(i.TodoList, parsedId)
		return todo, true
	}
	return Todo{}, false
}

func (i *InMemoryTodoRepository) Get() map[uuid.UUID]Todo {
	return i.TodoList
}
