package main

import "fmt"

type No struct {
	Valor   string
	Proximo *No
}

type Fila struct {
	Head *No // Ponto de saída (Dequeue)
	Tail *No // Ponto de entrada (Enqueue)
}

func (f *Fila) IsEmpty() bool {
	return f.Head == nil
}

// Enqueue adiciona um elemento no FINAL da fila
func (f *Fila) Enqueue(valor string) {
	novoNo := &No{Valor: valor}

	if f.IsEmpty() {
		f.Head = novoNo
		f.Tail = novoNo
		return
	}

	f.Tail.Proximo = novoNo
	f.Tail = novoNo
}

// Dequeue remove e retorna o elemento do INÍCIO da fila
func (f *Fila) Dequeue() (string, bool) {
	if f.IsEmpty() {
		return "", false
	}

	valorRemovido := f.Head
	f.Head = f.Head.Proximo

	if f.Head == nil {
		f.Tail = nil
	}

	return valorRemovido.Valor, true
}

func main() {
	filaMensagens := Fila{}

	fmt.Println("Enfileirando mensagens...")
	filaMensagens.Enqueue("email_cliente_1")
	filaMensagens.Enqueue("email_cliente_2")
	filaMensagens.Enqueue("email_cliente_3")

	fmt.Println("\nProcessando fila...")
	for !filaMensagens.IsEmpty() {
		msg, _ := filaMensagens.Dequeue()
		fmt.Printf("Enviado: %s\n", msg) // Deve processar na ordem: 1, depois 2, depois 3
	}
}
