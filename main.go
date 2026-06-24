package main

import (
	"banco/clientes"
	"banco/contas"
	"fmt"
)

func PagarBoleto(conta verificarConta, valorBoleto float64) {
	conta.Sacar(valorBoleto)
}

type verificarConta interface {
	Sacar(valor float64) string
}

func main() {

	clienteDiogo := clientes.Cliente{
		CPF:       "123.456.789-00",
		Nome:      "Diogo",
		Profissao: "Desenvolvedor",
	}
	contaDiogo := contas.ContaCorrente{
		NumeroAgencia: 123,
		NumeroConta:   456,
		Titular:       clienteDiogo,
	}

	contaDiogo.Depositar(1000)
	contaDiogo.Sacar(500)
	PagarBoleto(&contaDiogo, 200)
	contaDiogo.Transferir(100, &contaDiogo)
	fmt.Println(contaDiogo)

}
