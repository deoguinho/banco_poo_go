package contas

import (
	"banco/clientes"
)

type ContaCorrente struct {
	NumeroAgencia int
	NumeroConta   int
	Titular       clientes.Cliente
	saldo         float64
}

func (c *ContaCorrente) Sacar(valor float64) string {
	if valor > 0 && valor <= c.saldo {
		c.saldo -= valor
		return "Saque de realizado com sucesso"
	}
	return "Saque insuficiente"
}
func (c *ContaCorrente) Depositar(valor float64) (string, float64) {
	if valor > 0 {
		c.saldo += valor
		return "Depósito realizado com sucesso", c.saldo
	}
	return "Valor inválido", c.saldo
}

func (c *ContaCorrente) Transferir(valor float64, contaDestino *ContaCorrente) (string, float64) {
	if valor > 0 && valor <= c.saldo {
		c.saldo -= valor
		contaDestino.Depositar(valor)
		return "Transferência realizada com sucesso", c.saldo
	}
	return "Transferência insuficiente", c.saldo
}

func (c *ContaCorrente) Saldo() float64 {
	return c.saldo
}
