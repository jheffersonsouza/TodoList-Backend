# Objetivo do Projeto

Este repositório tem como objetivo realizar um desafio de backend em Go, enquanto aprendo mais a linguagem. Estou utilizando a documentação oficial do Go e o Gemini com um [contexto customizado](GEMINI.md).
A ideia é começar com o que seria a lógica de uma TODO list e depois inserir um servidor rest do Go.
Além disso estou vendo videos sobre na Udemy e Alura. Ainda não cheguei a ver no yt


Estrutura planejada dos dados
Todo tem um texto e booleana, dai tem o equivalente ao hashmap do java
com uma key que é um id(que to usando o do google que vi no twitter) e ai o valor é
todo. So que no futuro eu tenho que diferenciar usuarios
ja q aqui é um sistema de todo unico por enquanto

Pensei em usar id pra usuario(talvez um que seja incremental) e ai cada usuario tem uma lista de Todo.
seria tipo map[uuid][]Todo. Implementar isso depois de ver mais videos sobre como fazer uma rest api em Go.

Acabou sendo isso, so que a maneira que implementei é muito inferior, com certeza go deve ter algo mais eficiente.

TODO:
- Ver sobre rest api no Go
- Ver sobre concorrencia(acho que as goroutines)
- entender melhor as estruturas do Go (ter que fazer o shift no slice pra remover um elemento com certeza deve ter algo mais pratico)
- Criar um project pra melhor organização das tarefas(usar a llm pra classificar dificuldade que é aprender cada assunto da task)


