package main

import (
	"fmt"
	"todolist-backend/src/repository"

	"github.com/google/uuid"
)

func main() {
	fmt.Println("Iniciando!")
	inMemoryTodoRepository := repository.InMemoryTodoRepository{TodoList: make(map[uuid.UUID]repository.Todo)}

	inMemoryTodoRepository.Add("Lavar a casa")
	inMemoryTodoRepository.Add("Limpar as louças")
	inMemoryTodoRepository.Add("Fazer dever de casa")

	// preciso revisar melhor ocmo funciona os ponteiro, e a passa de por referencia ou valor de cada tipo
	printState(&inMemoryTodoRepository)

	// troca o primeiro usando essa gambiarra so rpa teste, depois ver o eq ao random choice do Go
	id := ""
	for k, _ := range inMemoryTodoRepository.TodoList {
		id = k.String()
		inMemoryTodoRepository.Toggle(id)
		break
	}
	fmt.Println(" ")
	printState(&inMemoryTodoRepository)
	fmt.Println(inMemoryTodoRepository.Pop(id))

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
