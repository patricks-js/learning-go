package main

import "fmt"

// No representa cada "gaveta" espalhada na memória
type Node struct {
	Valor   int
	Proximo *Node // Ponteiro que aponta para o próximo Nó na memória RAM
}

// ListaEncadeada gerencia o ponto de entrada da nossa estrutura
type ListaEncadeada struct {
	Head *Node // Ponteiro para o primeiríssimo nó da lista
}

func (l *ListaEncadeada) AdicionarNoFinal(valor int) {
	novoNo := &Node{Valor: valor}

	if l.Head == nil {
		l.Head = novoNo
		return
	}

	atual := l.Head // 10

	for atual.Proximo != nil {
		atual = atual.Proximo
	}

	atual.Proximo = novoNo
}

func (l *ListaEncadeada) AchaElemento(valor int) {
	atual := l.Head

	for atual.Proximo != nil {
		if atual.Valor == valor {
			fmt.Println("Achou")
		}

		atual = atual.Proximo
	}
}

func runLinkedList() {
	lista := ListaEncadeada{}

	lista.AdicionarNoFinal(10)
	lista.AdicionarNoFinal(20)
	lista.AdicionarNoFinal(30)
	lista.AdicionarNoFinal(40)
	lista.AdicionarNoFinal(50)
	lista.AdicionarNoFinal(60)
	lista.AdicionarNoFinal(70)
	lista.AdicionarNoFinal(80)
	lista.AdicionarNoFinal(90)
	lista.AdicionarNoFinal(100)

	lista.AchaElemento(80)
}
