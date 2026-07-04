package main

import "fmt"

type Transacao struct {
	ID    int
	Valor float64
}

func BuscarCombinacoesOtimizado(transacoes []Transacao, alvo float64) [][]Transacao {
	var combinacoesEncontradas [][]Transacao

	mapaTransacoes := make(map[float64]Transacao)

	for _, t := range transacoes {
		complemento := alvo - t.Valor

		if mt, ok := mapaTransacoes[complemento]; ok {
			combinacoesEncontradas = append(combinacoesEncontradas, []Transacao{t, mt})
		}

		mapaTransacoes[t.Valor] = t
	}

	return combinacoesEncontradas
}

func runPares() {
	lista := []Transacao{
		{ID: 1, Valor: 100.0},
		{ID: 5, Valor: 400.0},
		{ID: 6, Valor: 100.0},
		{ID: 2, Valor: 200.0},
		{ID: 3, Valor: 300.0},
		{ID: 4, Valor: 400.0},
	}

	alvo := 500.0
	resultados := BuscarCombinacoesOtimizado(lista, alvo)
	fmt.Printf("Pares otimizados encontrados: %v\n", resultados)
}
