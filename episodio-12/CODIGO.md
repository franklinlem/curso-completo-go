# Código — Episódio 12: Generics

Fonte dedicada só com código para o NotebookLM (Módulo 3 — O jeito Go, episódio que fecha o módulo).
Subir este arquivo como fonte junto com o roteiro do episódio 12.
Cada bloco abaixo é um slide de código: exibir integralmente, sem resumir.
Cada bloco é um programa completo: rode um de cada vez, no projeto ola-go do episódio 1 (troque o main.go ou crie uma pasta por exemplo).
Todos os programas foram testados com Go 1.27.4.

## 1. O problema: sem generics, ou `any` ou repetir código

```go
package main

import "fmt"

// Com any, perde-se a segurança de tipos: o compilador não ajuda.
func PrimeiroAny(lista []any) any {
	return lista[0]
}

func main() {
	nomes := []any{"go", "rust"}
	primeiro := PrimeiroAny(nomes)
	// Precisa de type assertion — e pode dar panic se errar o tipo.
	fmt.Println(primeiro.(string))
}
```

Saída esperada:

```text
go
```

## 2. Função genérica: `[T any]` e inferência de tipo

```go
package main

import "fmt"

// T é um parâmetro de tipo: a função funciona para qualquer tipo.
func Primeiro[T any](lista []T) T {
	return lista[0]
}

func main() {
	// O compilador infere T a partir do argumento.
	fmt.Println(Primeiro([]string{"go", "rust"}))
	fmt.Println(Primeiro([]int{10, 20}))
}
```

Saída esperada:

```text
go
10
```

## 3. Constraint: limitar quais tipos são aceitos

```go
package main

import "fmt"

// Numero é uma constraint: só int e float64 (e derivados) entram.
type Numero interface {
	~int | ~float64
}

func Soma[T Numero](lista []T) T {
	var total T
	for _, v := range lista {
		total += v
	}
	return total
}

func main() {
	fmt.Println(Soma([]int{1, 2, 3}))
	fmt.Println(Soma([]float64{1.5, 2.5}))
}
```

Saída esperada:

```text
6
4
```

## 4. O `~`: aceitar tipos derivados do tipo base

```go
package main

import "fmt"

type Numero interface {
	~int | ~float64 // o ~ inclui tipos com esse tipo subjacente
}

func Soma[T Numero](lista []T) T {
	var total T
	for _, v := range lista {
		total += v
	}
	return total
}

type Celsius float64 // tipo próprio, subjacente float64

func main() {
	fmt.Println(Soma([]Celsius{20, 22}))
}
```

Saída esperada:

```text
42
```

Sem o `~`, `Celsius` seria recusado: a constraint aceitaria só `float64` exato.

## 5. `comparable`: tipos que aceitam `==`

```go
package main

import "fmt"

func Contem[T comparable](lista []T, alvo T) bool {
	for _, v := range lista {
		if v == alvo {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println(Contem([]string{"a", "b"}, "b"))
	fmt.Println(Contem([]int{1, 2, 3}, 9))
}
```

Saída esperada:

```text
true
false
```

## 6. `cmp.Ordered`: tipos que aceitam `<` e `>`

```go
package main

import (
	"cmp"
	"fmt"
)

func Maior[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func main() {
	fmt.Println(Maior(10, 20))
	fmt.Println(Maior("banana", "abacaxi"))
}
```

Saída esperada:

```text
20
banana
```

## 7. Tipo genérico: uma pilha para qualquer tipo

```go
package main

import "fmt"

type Pilha[T any] struct {
	itens []T
}

func (p *Pilha[T]) Empilhar(v T) {
	p.itens = append(p.itens, v)
}

func (p *Pilha[T]) Desempilhar() T {
	topo := p.itens[len(p.itens)-1]
	p.itens = p.itens[:len(p.itens)-1]
	return topo
}

func main() {
	p := Pilha[string]{}
	p.Empilhar("primeiro")
	p.Empilhar("segundo")
	fmt.Println(p.Desempilhar())
}
```

Saída esperada:

```text
segundo
```

## 8. Dois parâmetros de tipo: transformar uma lista em outra

```go
package main

import "fmt"

// T entra, U sai: os tipos podem ser diferentes.
func Transformar[T, U any](lista []T, f func(T) U) []U {
	resultado := make([]U, len(lista))
	for i, v := range lista {
		resultado[i] = f(v)
	}
	return resultado
}

func main() {
	dobros := Transformar([]int{1, 2, 3}, func(n int) int { return n * 2 })
	fmt.Println(dobros)

	textos := Transformar([]int{1, 2}, func(n int) string {
		return fmt.Sprintf("n=%d", n)
	})
	fmt.Println(textos)
}
```

Saída esperada:

```text
[2 4 6]
[n=1 n=2]
```

## 9. Constraint com métodos: interface clássica como limite

```go
package main

import "fmt"

type Stringer interface {
	String() string
}

func Imprimir[T Stringer](v T) {
	fmt.Println(v.String())
}

type Usuario struct{ Nome string }

func (u Usuario) String() string { return "usuário: " + u.Nome }

func main() {
	Imprimir(Usuario{Nome: "Franklin"})
}
```

Saída esperada:

```text
usuário: Franklin
```

## 10. Generics na biblioteca padrão: o pacote `slices`

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	nomes := []string{"Carlos", "Ana", "Bruno"}
	slices.Sort(nomes)
	fmt.Println(nomes)
	fmt.Println(slices.Contains(nomes, "Ana"))

	nums := []int{5, 3, 8, 1}
	fmt.Println(slices.Max(nums), slices.Min(nums))
}
```

Saída esperada:

```text
[Ana Bruno Carlos]
true
8 1
```

Antes dos generics, ordenar exigia `sort.Strings`, `sort.Ints` e uma função para cada tipo. Hoje, uma só.

---

## Erros comuns (mostrar na tela)

### Erro 1 — Operar sobre `T any` como se fosse número

```go
package main

func Soma[T any](a, b T) T {
	return a + b // any não garante que + existe
}

func main() { Soma(1, 2) }
```

Erro do compilador: `invalid operation: operator + not defined on a (variable of type T constrained by any)`

A correção é usar uma constraint que garanta a operação, como `Numero` do bloco 3.

### Erro 2 — Tipo fora da constraint

```go
package main

type Numero interface {
	~int | ~float64
}

func Soma[T Numero](lista []T) T {
	var total T
	for _, v := range lista {
		total += v
	}
	return total
}

func main() {
	Soma([]string{"a", "b"}) // string não é Numero
}
```

Erro do compilador: `string does not satisfy Numero (string missing in ~int | ~float64)`

### Erro 3 — Esquecer o caso da lista vazia

```go
package main

import "fmt"

func Primeiro[T any](lista []T) T {
	return lista[0] // e se a lista estiver vazia?
}

func main() {
	fmt.Println(Primeiro([]int{}))
}
```

Erro em tempo de execução: `panic: index out of range [0] with length 0`

Generics não protegem contra lógica errada: trate o caso vazio ou devolva `(T, bool)`.
