package contas

import (
	"banco/clientes"
)

type ContaPoupanca struct {
	Titular       clientes.Cliente
	NumeroAgencia int
	NumeroConta   int
	Operacao      int
	saldo         float64
}

func (c *ContaPoupanca) Sacar(valor float64) string {
	if valor > 0 && valor <= c.saldo {
		c.saldo -= valor
		return "Saque de realizado com sucesso"
	}
	return "Saque insuficiente"

}
func (c *ContaPoupanca) Depositar(valor float64) (string, float64) {
	if valor > 0 {
		c.saldo += valor
		return "Depósito realizado com sucesso", c.saldo
	}
	return "Valor inválido", c.saldo
}

func (c *ContaPoupanca) Saldo() float64 {
	return c.saldo
}
