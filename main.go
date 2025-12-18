package main

import (
	"fmt"
	"todolist-backend/src/repository"

	"math/rand/v2"

	"github.com/google/uuid"
)

func main() {

}

func main_test() {
	fmt.Println("Iniciando!")
	inMemoryTodoRepository := repository.InMemoryTodoRepository{TodoList: make(map[uuid.UUID]repository.Todo)}

	inMemoryTodoRepository.Add("Lavar a casa")
	inMemoryTodoRepository.Add("Limpar as louças")
	inMemoryTodoRepository.Add("Fazer dever de casa")

	// preciso revisar melhor ocmo funciona os ponteiro, e a passa de por referencia ou valor de cada tipo
	printState(&inMemoryTodoRepository)

	id, err := choice(inMemoryTodoRepository.TodoList)
	if !err {
		inMemoryTodoRepository.Toggle(id)
	}

	fmt.Println(" ")
	printState(&inMemoryTodoRepository)

	id2, err := choice(inMemoryTodoRepository.TodoList)
	if !err {
		fmt.Println(inMemoryTodoRepository.Pop(id2))
	}

	fmt.Println(" ")
	printState(&inMemoryTodoRepository)
}
func printState(todoRepo repository.ITodoRepository) {
	for _, v := range todoRepo.Get() {
		sel := "[]" // n selecionado por padrao
		if v.Completed {
			sel = "[X]"
		}
		fmt.Print(sel)
		fmt.Println(" -", v.Text)
	}
}
func choice(todoList map[uuid.UUID]repository.Todo) (id uuid.UUID, err bool) {
	i := rand.IntN(len(todoList))
	count := 0
	for key := range todoList {
		if count == i {
			return key, false
		}
		count++
	}
	return uuid.UUID{}, true
}
