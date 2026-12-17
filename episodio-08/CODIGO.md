# Código — Episódio 8: Ponteiros

Fonte dedicada só com código para o NotebookLM (Módulo 2 — Dados, episódio que fecha o módulo).
Subir este arquivo como fonte junto com o roteiro do episódio 8.
Cada bloco abaixo é um slide de código: exibir integralmente, sem resumir.
Cada bloco é um programa completo: rode um de cada vez, no projeto ola-go do episódio 1 (troque o main.go ou crie uma pasta por exemplo).

## 1. Endereço e valor: `&` pega o endereço, `*` lê o valor

```go
package main

import "fmt"

func main() {
	idade := 30
	p := &idade // p é *int: guarda o ENDEREÇO de idade

	fmt.Println("idade:", idade)
	fmt.Println("*p (valor no endereço):", *p)
	fmt.Printf("tipo de p: %T\n", p)

	*p = 31 // escreve no endereço: idade muda junto
	fmt.Println("idade depois de *p = 31:", idade)
}
```

Saída esperada:

```text
idade: 30
*p (valor no endereço): 30
tipo de p: *int
idade depois de *p = 31: 31
```

## 2. Função recebe cópia: sem ponteiro, a alteração se perde

```go
package main

import "fmt"

// Sem ponteiro: a função recebe uma CÓPIA do número.
func dobrarErrado(n int) {
	n = n * 2
}

// Com ponteiro (*int): a função altera o original.
func dobrar(n *int) {
	*n = *n * 2
}

func main() {
	valor := 10
	dobrarErrado(valor)
	fmt.Println("depois de dobrarErrado:", valor) // continua 10

	dobrar(&valor) // passa o endereço
	fmt.Println("depois de dobrar:", valor) // agora sim: 20
}
```

Saída esperada:

```text
depois de dobrarErrado: 10
depois de dobrar: 20
```

## 3. Ponteiro para struct: `p.Campo` sem precisar de `(*p).Campo`

```go
package main

import "fmt"

type Pessoa struct {
	Nome  string
	Idade int
}

func aniversario(p *Pessoa) {
	p.Idade++ // Go dereferencia sozinho: equivale a (*p).Idade++
}

func main() {
	ana := Pessoa{Nome: "Ana", Idade: 30}
	aniversario(&ana)
	aniversario(&ana)
	fmt.Printf("%+v\n", ana)
}
```

Saída esperada:

```text
{Nome:Ana Idade:32}
```

## 4. `new` e `&Struct{}`: duas formas de criar já com ponteiro

```go
package main

import "fmt"

type Config struct {
	Porta int
	Debug bool
}

func main() {
	a := new(Config) // *Config apontando para o zero value
	fmt.Printf("new: %+v\n", *a)

	b := &Config{Porta: 8080, Debug: true} // já nasce preenchido
	fmt.Printf("&Config{}: %+v\n", *b)

	// Na prática, &Struct{...} é a forma mais usada.
}
```

Saída esperada:

```text
new: {Porta:0 Debug:false}
&Config{}: {Porta:8080 Debug:true}
```

## 5. Ponteiro nil: o zero value de um ponteiro — confira antes de usar

```go
package main

import "fmt"

type Usuario struct{ Nome string }

func saudar(u *Usuario) {
	if u == nil { // sempre confira antes de dereferenciar
		fmt.Println("usuário não encontrado")
		return
	}
	fmt.Println("olá,", u.Nome)
}

func main() {
	var ninguem *Usuario // zero value de ponteiro é nil
	saudar(ninguem)
	saudar(&Usuario{Nome: "Ana"})
}
```

Saída esperada:

```text
usuário não encontrado
olá, Ana
```

## 6. Ponteiro como campo opcional: nil = "não informado"

```go
package main

import "fmt"

type Cadastro struct {
	Nome     string
	Apelido  *string // opcional: nil quando não informado
}

func main() {
	apelido := "Frank"
	com := Cadastro{Nome: "Franklin", Apelido: &apelido}
	sem := Cadastro{Nome: "Ana"} // Apelido fica nil

	for _, c := range []Cadastro{com, sem} {
		if c.Apelido != nil {
			fmt.Printf("%s (%s)\n", c.Nome, *c.Apelido)
		} else {
			fmt.Printf("%s (sem apelido)\n", c.Nome)
		}
	}
}
```

Saída esperada:

```text
Franklin (Frank)
Ana (sem apelido)
```

## 7. Slice e map já são referência: não precisam de ponteiro para alterar

```go
package main

import "fmt"

// Slice: alterar um elemento dentro da função afeta o original,
// mesmo sem ponteiro — o slice já aponta para o array interno.
func zerarPrimeiro(numeros []int) {
	numeros[0] = 0
}

// Map: idem, já é referência.
func registrar(m map[string]int) {
	m["visitas"]++
}

func main() {
	numeros := []int{1, 2, 3}
	zerarPrimeiro(numeros)
	fmt.Println("slice depois:", numeros)

	contador := map[string]int{}
	registrar(contador)
	registrar(contador)
	fmt.Println("map depois:", contador)
}
```

Saída esperada:

```text
slice depois: [0 2 3]
map depois: map[visitas:2]
```

## 8. Quando NÃO usar ponteiro: valores pequenos e imutáveis vão por valor

```go
package main

import "fmt"

type Ponto struct{ X, Y int }

// Só lê e é pequeno: passe por valor, simples e seguro.
func distanciaQuadrada(p Ponto) int {
	return p.X*p.X + p.Y*p.Y
}

// Precisa alterar o original: aí sim, ponteiro.
func mover(p *Ponto, dx, dy int) {
	p.X += dx
	p.Y += dy
}

func main() {
	p := Ponto{X: 3, Y: 4}
	fmt.Println("distância²:", distanciaQuadrada(p))
	mover(&p, 1, -1)
	fmt.Println("depois de mover:", p)
}
```

Saída esperada:

```text
distância²: 25
depois de mover: {4 3}
```

## 9. Escape analysis na prática: retornar ponteiro de variável local é seguro

```go
package main

import "fmt"

type Conta struct {
	Titular string
	Saldo   float64
}

// Em C isso seria bug (ponteiro para variável local morta).
// Em Go, o compilador move a variável para o heap: é seguro.
func novaConta(titular string) *Conta {
	conta := Conta{Titular: titular, Saldo: 100}
	return &conta
}

func main() {
	conta := novaConta("Ana")
	conta.Saldo += 50
	fmt.Printf("%+v\n", *conta)
}
```

Saída esperada:

```text
{Titular:Ana Saldo:150}
```

## 10. Projeto do episódio: carrinho com itens por ponteiro e total

```go
package main

import "fmt"

type Item struct {
	Nome  string
	Preco float64
	Qtd   int
}

type Carrinho struct {
	Itens []*Item // ponteiros: ajustar a qtd altera o item original
}

func (c *Carrinho) Adicionar(nome string, preco float64) {
	c.Itens = append(c.Itens, &Item{Nome: nome, Preco: preco, Qtd: 1})
}

func (c *Carrinho) Total() float64 {
	total := 0.0
	for _, item := range c.Itens {
		total += item.Preco * float64(item.Qtd)
	}
	return total
}

func main() {
	carrinho := &Carrinho{}
	carrinho.Adicionar("Teclado", 199.90)
	carrinho.Adicionar("Mouse", 89.90)

	carrinho.Itens[1].Qtd = 2 // dois mouses: altera o item original

	for _, item := range carrinho.Itens {
		fmt.Printf("%s x%d = R$ %.2f\n", item.Nome, item.Qtd, item.Preco*float64(item.Qtd))
	}
	fmt.Printf("Total: R$ %.2f\n", carrinho.Total())
}
```

Saída esperada:

```text
Teclado x1 = R$ 199.90
Mouse x2 = R$ 179.80
Total: R$ 379.70
```

## Erros que não compilam (mostrar o erro na tela)

### Erro 1 — dereferenciar ponteiro nil (panic em tempo de execução)

```go
package main

import "fmt"

func main() {
	var p *int // nil: não aponta para nada
	fmt.Println(*p) // panic: invalid memory address or nil pointer dereference
}
```

Erro em tempo de execução: `panic: runtime error: invalid memory address or nil pointer dereference`

### Erro 2 — passar valor onde a função espera ponteiro

```go
package main

import "fmt"

func dobrar(n *int) { *n = *n * 2 }

func main() {
	valor := 10
	dobrar(valor) // faltou o &: a função espera *int
	fmt.Println(valor)
}
```

Erro do compilador: `cannot use valor (variable of type int) as *int value in argument to dobrar`

### Erro 3 — pegar endereço de valor que não é variável

```go
package main

import "fmt"

func main() {
	p := &42 // só dá para pegar endereço de variável, não de literal
	fmt.Println(*p)
}
```

Erro do compilador: `invalid operation: cannot take address of 42 (untyped int constant)`
