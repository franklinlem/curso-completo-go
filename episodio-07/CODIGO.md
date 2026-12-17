# Código — Episódio 7: Structs, métodos e embedding

Fonte dedicada só com código para o NotebookLM (Módulo 2 — Dados).
Subir este arquivo como fonte junto com o roteiro do episódio 7.
Cada bloco abaixo é um slide de código: exibir integralmente, sem resumir.
Cada bloco é um programa completo: rode um de cada vez, no projeto ola-go do episódio 1 (troque o main.go ou crie uma pasta por exemplo).

## 1. Struct básica: campos nomeados e zero value

```go
package main

import "fmt"

type Pessoa struct {
	Nome  string
	Idade int
}

func main() {
	ana := Pessoa{Nome: "Ana", Idade: 30} // literal com campos nomeados
	var bruno Pessoa                      // zero value: "" e 0

	fmt.Println(ana)
	fmt.Printf("%+v\n", ana) // %+v mostra os nomes dos campos
	fmt.Printf("bruno: nome=%q idade=%d\n", bruno.Nome, bruno.Idade)
}
```

Saída esperada:

```text
{Ana 30}
{Nome:Ana Idade:30}
bruno: nome="" idade=0
```

## 2. Struct é valor: cópia independente e comparação com `==`

```go
package main

import "fmt"

type Ponto struct{ X, Y int }

func main() {
	a := Ponto{X: 1, Y: 2}
	b := Ponto{1, 2} // literal posicional: na ordem dos campos
	c := a           // struct é valor: c é uma cópia
	c.X = 99

	fmt.Println("a == b?", a == b) // structs comparáveis com ==
	fmt.Println("a:", a, "c:", c)  // mexer na cópia não afeta o original
}
```

Saída esperada:

```text
a == b? true
a: {1 2} c: {99 2}
```

## 3. Métodos: função com receptor (por valor, só lê)

```go
package main

import "fmt"

type Retangulo struct {
	Largura, Altura float64
}

// Método: função com receptor. Aqui o receptor é por valor (só lê).
func (r Retangulo) Area() float64 {
	return r.Largura * r.Altura
}

func (r Retangulo) Perimetro() float64 {
	return 2 * (r.Largura + r.Altura)
}

func main() {
	quadro := Retangulo{Largura: 3, Altura: 4}
	fmt.Println("área:", quadro.Area())
	fmt.Println("perímetro:", quadro.Perimetro())
}
```

Saída esperada:

```text
área: 12
perímetro: 14
```

## 4. Receptor por ponteiro altera o original; por valor, não

```go
package main

import "fmt"

type Contador struct{ Valor int }

// Receptor por ponteiro (*Contador): o método altera o original.
func (c *Contador) Incrementar() {
	c.Valor++
}

// Receptor por valor: recebe uma cópia — a alteração se perde.
func (c Contador) IncrementarErrado() {
	c.Valor++
}

func main() {
	contador := Contador{}
	contador.Incrementar()
	contador.Incrementar()
	contador.IncrementarErrado() // não faz efeito no original
	fmt.Println("valor final:", contador.Valor)
}
```

Saída esperada:

```text
valor final: 2
```

## 5. Sem construtor: a convenção `NewX` com validação

```go
package main

import "fmt"

type Conta struct {
	Titular string
	Saldo   float64
}

// Go não tem construtor: a convenção é uma função NewX que valida.
func NewConta(titular string, saldoInicial float64) (Conta, error) {
	if titular == "" {
		return Conta{}, fmt.Errorf("titular não pode ser vazio")
	}
	if saldoInicial < 0 {
		return Conta{}, fmt.Errorf("saldo inicial não pode ser negativo")
	}
	return Conta{Titular: titular, Saldo: saldoInicial}, nil
}

func main() {
	conta, err := NewConta("Ana", 500)
	fmt.Println(conta, "erro:", err)

	_, err = NewConta("", 100)
	fmt.Println("erro:", err)
}
```

Saída esperada:

```text
{Ana 500} erro: <nil>
erro: titular não pode ser vazio
```

## 6. Embedding: campos e métodos promovidos (composição, não herança)

```go
package main

import "fmt"

type Animal struct{ Nome string }

func (a Animal) Apresentar() string {
	return "eu sou " + a.Nome
}

// Embedding: Cachorro embute Animal (sem nome de campo).
type Cachorro struct {
	Animal
	Raca string
}

func main() {
	rex := Cachorro{Animal: Animal{Nome: "Rex"}, Raca: "Vira-lata"}

	fmt.Println(rex.Nome)         // campo promovido de Animal
	fmt.Println(rex.Apresentar()) // método promovido de Animal
	fmt.Println(rex.Raca)
}
```

Saída esperada:

```text
Rex
eu sou Rex
Vira-lata
```

## 7. Método próprio sombreia o promovido — o embutido continua acessível

```go
package main

import "fmt"

type Veiculo struct{ Modelo string }

func (v Veiculo) Buzinar() string { return "bip!" }

type Carro struct {
	Veiculo
	Portas int
}

// Método próprio com o mesmo nome: sombreia o promovido.
func (c Carro) Buzinar() string { return "FOOOM!" }

func main() {
	carro := Carro{Veiculo: Veiculo{Modelo: "Logan"}, Portas: 4}

	fmt.Println(carro.Buzinar())         // o do Carro
	fmt.Println(carro.Veiculo.Buzinar()) // o embutido continua acessível
}
```

Saída esperada:

```text
FOOOM!
bip!
```

## 8. Tags de struct: JSON com `encoding/json`

```go
package main

import (
	"encoding/json"
	"fmt"
)

type Produto struct {
	Nome  string  `json:"nome"`
	Preco float64 `json:"preco"`
	// Campo não exportado (minúscula) fica fora do JSON.
	custo float64
}

func main() {
	produto := Produto{Nome: "Teclado", Preco: 199.90, custo: 120}

	dados, _ := json.Marshal(produto)
	fmt.Println(string(dados))

	var lido Produto
	json.Unmarshal([]byte(`{"nome":"Mouse","preco":89.9}`), &lido)
	fmt.Printf("%+v\n", lido)
}
```

Saída esperada:

```text
{"nome":"Teclado","preco":199.9}
{Nome:Mouse Preco:89.9 custo:0}
```

## 9. Slice de structs + ordenação com `slices.SortFunc`

```go
package main

import (
	"fmt"
	"slices"
)

type Aluno struct {
	Nome string
	Nota float64
}

func main() {
	alunos := []Aluno{
		{Nome: "Carla", Nota: 7.5},
		{Nome: "Ana", Nota: 9.0},
		{Nome: "Bruno", Nota: 8.2},
	}

	slices.SortFunc(alunos, func(a, b Aluno) int {
		if a.Nota > b.Nota { // maior nota primeiro
			return -1
		}
		if a.Nota < b.Nota {
			return 1
		}
		return 0
	})

	for _, aluno := range alunos {
		fmt.Printf("%s: %.1f\n", aluno.Nome, aluno.Nota)
	}
}
```

Saída esperada:

```text
Ana: 9.0
Bruno: 8.2
Carla: 7.5
```

## 10. Projeto do episódio: conta bancária com saldo privado e métodos

```go
package main

import "fmt"

type Conta struct {
	Titular string
	saldo   float64 // privado: só muda pelos métodos
}

func NewConta(titular string) *Conta {
	return &Conta{Titular: titular}
}

func (c *Conta) Depositar(valor float64) {
	if valor > 0 {
		c.saldo += valor
	}
}

func (c *Conta) Sacar(valor float64) error {
	if valor > c.saldo {
		return fmt.Errorf("saldo insuficiente: %.2f", c.saldo)
	}
	c.saldo -= valor
	return nil
}

func (c *Conta) Saldo() float64 { return c.saldo }

func main() {
	conta := NewConta("Ana")
	conta.Depositar(1000)
	conta.Depositar(250.50)

	if err := conta.Sacar(300); err != nil {
		fmt.Println("erro:", err)
	}
	if err := conta.Sacar(2000); err != nil {
		fmt.Println("erro:", err)
	}

	fmt.Printf("%s tem R$ %.2f\n", conta.Titular, conta.Saldo())
}
```

Saída esperada:

```text
erro: saldo insuficiente: 950.50
Ana tem R$ 950.50
```

## Erros que não compilam (mostrar o erro na tela)

### Erro 1 — acessar campo que não existe

```go
package main

import "fmt"

type Pessoa struct{ Nome string }

func main() {
	p := Pessoa{Nome: "Ana"}
	fmt.Println(p.Idade) // campo que não existe na struct
}
```

Erro do compilador: `p.Idade undefined (type Pessoa has no field or method Idade)`

### Erro 2 — literal posicional faltando campo

```go
package main

import "fmt"

type Ponto struct{ X, Y int }

func main() {
	p := Ponto{1} // literal posicional exige todos os campos
	fmt.Println(p)
}
```

Erro do compilador: `too few values in struct literal of type Ponto`

### Erro 3 — comparar struct que contém slice

```go
package main

import "fmt"

type Turma struct {
	Nome   string
	Alunos []string // slice não é comparável
}

func main() {
	a := Turma{Nome: "A"}
	b := Turma{Nome: "A"}
	fmt.Println(a == b) // struct com slice não pode ser comparada com ==
}
```

Erro do compilador: `invalid operation: a == b (struct containing []string cannot be compared)`
