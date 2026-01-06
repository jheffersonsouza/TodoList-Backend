package main

import (
	"fmt"
	"todolist-backend/src/repository"

	"math/rand/v2"

	"github.com/google/uuid"
)

func main() {
	inMemoryTodoRepository := repository.InMemoryTodoRepository{UserList: make(map[uuid.UUID][]repository.Todo)}

	user1 := uuid.New()
	user2 := uuid.New()

	fmt.Println("user 1 - Adicionando tarefas")
	inMemoryTodoRepository.Add(user1, "Lavar a casa")
	inMemoryTodoRepository.Add(user1, "Limpar as louças")

	fmt.Println("u2 - adicioando tarefas")
	inMemoryTodoRepository.Add(user2, "Fazer dever de casa")
	inMemoryTodoRepository.Add(user2, "Estudar Go")

	fmt.Println("memoria inicial:")
	printState(&inMemoryTodoRepository)

	fmt.Println("u1 - toggle em tarefa aleatoria")
	if taskId, ok := choice(inMemoryTodoRepository.UserList[user1]); ok {
		inMemoryTodoRepository.Toggle(user1, taskId)
	}

	fmt.Println("u2 - remover tarefa aleatoria")
	if taskId, ok := choice(inMemoryTodoRepository.UserList[user2]); ok {
		inMemoryTodoRepository.Pop(user2, taskId)
	}

	fmt.Println("Banco final:")
	printState(&inMemoryTodoRepository)
}

func printState(todoRepo repository.ITodoRepository) {
	for userId, todoList := range todoRepo.Get() {
		fmt.Printf("User: %s\n", userId)
		for _, v := range todoList {
			sel := "[]" // n selecionado por padrao
			if v.Completed {
				sel = "[X]"
			}
			fmt.Print(sel)
			fmt.Println(" -", v.Text)
		}
	}
}

func choice(todoList []repository.Todo) (id uuid.UUID, ok bool) {
	if len(todoList) == 0 {
		return uuid.UUID{}, false
	}
	i := rand.IntN(len(todoList))
	return todoList[i].Id, true
}
