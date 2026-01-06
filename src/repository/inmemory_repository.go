package repository

import "github.com/google/uuid"

type InMemoryTodoRepository struct {
	UserList map[uuid.UUID][]Todo
}

type Todo struct {
	Id        uuid.UUID
	Text      string
	Completed bool
}

// Mapa <Id(uuid.UUID), V: Todo>
// Mapa <K: , V: {text, enabled} >

// Toggle /* Retorna o estado atual e true se trocado com suceso, se res é false então enabled é false.
func (i *InMemoryTodoRepository) Toggle(userId uuid.UUID, taskId uuid.UUID) (enabled bool, res bool) {
	/* verifica se o usuario ta na lista
	depois itera sobre a lista de Todo dele e verifica se existe uma Todo com taskId
	se existir inverte o estado e salva
	se alguma cosia falhar ele vai sempre retornar false,false
	deve ter maneira muito mais facil e eficiente de fazer isso
	*/
	if TodoList, ok := i.UserList[userId]; ok {
		for index, todo := range TodoList {
			if ok := todo.Id == taskId; ok {
				todo.Completed = !todo.Completed
				TodoList[index] = todo
				i.UserList[userId] = TodoList
				return todo.Completed, true
			}
		}
	}
	return false, false
}

// Add /* Se ja ta na lista retorna false, do contrario true. Se o usuario nao existe cria um novo
func (i *InMemoryTodoRepository) Add(userId uuid.UUID, text string) (taskId uuid.UUID, res bool) {
	// preciso melhorar o tratamento de erro deve ter alguma lib que faz isso
	todo := Todo{uuid.New(), text, false}
	if TodoList, ok := i.UserList[userId]; ok {
		// verifica se a todo ja nao existe pro usuario
		for _, todo := range TodoList {
			if todo.Text == text {
				return uuid.UUID{}, false
			}
		}
		TodoList = append(TodoList, todo)
		i.UserList[userId] = TodoList
		return todo.Id, true
	} else {
		// usuario nao existe entao cria um novo
		i.UserList[userId] = []Todo{todo}
		return todo.Id, true
	}
}

// Pop /* Retornar true se tiver na lista do contrario false
func (i *InMemoryTodoRepository) Pop(userId uuid.UUID, taskId uuid.UUID) (target Todo, res bool) {
	if TodoList, ok := i.UserList[userId]; ok {
		for index, todo := range TodoList {
			if ok := todo.Id == taskId; ok {
				// fazer esse shift de slice no go nao é nada escalavel, deve ter solução melhor
				TodoList = append(TodoList[:index], TodoList[index+1:]...)
				i.UserList[userId] = TodoList
				return todo, true

			}
		}

	}
	return Todo{}, false
}

func (i *InMemoryTodoRepository) Get() map[uuid.UUID][]Todo {
	return i.UserList
}
