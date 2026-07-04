package main

import "fmt"

type Pilha struct {
	elementos []string
}

func (p *Pilha) IsEmpty() bool {
	return len(p.elementos) == 0
}

func (p *Pilha) Push(elemento string) {
	p.elementos = append(p.elementos, elemento)
}

func (p *Pilha) Pop() (string, bool) {
	if p.IsEmpty() {
		return "", false
	}

	lastIdx := len(p.elementos) - 1
	elementoRemovido := p.elementos[lastIdx]

	p.elementos[lastIdx] = ""
	p.elementos = p.elementos[:lastIdx]

	return elementoRemovido, true
}

func runStack() {
	historico := Pilha{}

	historico.Push("home_page")
	historico.Push("perfil_usuario")
	historico.Push("configuracoes")

	fmt.Println("Desfazendo última ação...")
	if tela, ok := historico.Pop(); ok {
		fmt.Printf("Saímos da tela: %s\n", tela) // Deve printar "configuracoes"
	}

	if tela, ok := historico.Pop(); ok {
		fmt.Printf("Saímos da tela: %s\n", tela) // Deve printar "perfil_usuario"
	}
}
