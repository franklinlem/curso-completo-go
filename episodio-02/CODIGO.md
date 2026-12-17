# Código — Episódio 2: Variáveis, constantes, tipos e zero values

Fonte dedicada só com código para o NotebookLM (Módulo 1 — Fundamentos).
Subir este arquivo como fonte junto com o roteiro do episódio 2.
Cada bloco abaixo é um slide de código: exibir integralmente, sem resumir.
Cada bloco é um programa completo: rode um de cada vez, no projeto ola-go do episódio 1 (troque o main.go ou crie uma pasta por exemplo).

## 1. Declarar variáveis — var e :=

```go
package main

import "fmt"

func main() {
	var nome string = "Franklin" // tipo declarado
	var idade int = 41
	cidade := "Ribeirão Preto" // := infere o tipo: string
	altura := 1.80             // float64 inferido
	ativo := true              // bool inferido

	fmt.Println(nome, idade, cidade, altura, ativo)
}
```

Saída esperada:

```text
Franklin 41 Ribeirão Preto 1.8 true
```

## 2. Zero values — o valor padrão de cada tipo

```go
package main

import "fmt"

func main() {
	var i int
	var f float64
	var s string
	var b bool
	var p *int
	var sl []string

	fmt.Println("int:", i)        // 0
	fmt.Println("float64:", f)    // 0
	fmt.Printf("string: %q\n", s) // "" (string vazia)
	fmt.Println("bool:", b)       // false
	fmt.Println("ponteiro:", p)   // <nil>
	fmt.Println("slice:", sl)     // []
}
```

Saída esperada:

```text
int: 0
float64: 0
string: ""
bool: false
ponteiro: <nil>
slice: []
```

## 3. Tipos básicos e o verbo %T

```go
package main

import "fmt"

func main() {
	var a int = 42
	var b int64 = 42
	var c float32 = 3.14
	var d float64 = 3.14
	var e string = "Go"
	var f bool = true
	var g byte = 'A' // byte é um apelido para uint8
	var h rune = 'ç' // rune é um apelido para int32

	fmt.Println(a, b, c, d, e, f, g, h)
	fmt.Printf("%T %T %T\n", a, g, h) // int uint8 int32
}
```

Saída esperada:

```text
42 42 3.14 3.14 Go true 65 231
int uint8 int32
```

## 4. Constantes — const, iota e constantes sem tipo

```go
package main

import "fmt"

const pi = 3.14159
const linguagem = "Go"

const (
	Domingo = iota // 0
	Segunda        // 1
	Terça          // 2
	Quarta         // 3
)

func main() {
	fmt.Println(pi, linguagem)
	fmt.Println(Domingo, Segunda, Terça, Quarta)
}
```

Saída esperada:

```text
3.14159 Go
0 1 2 3
```

```go
package main

import "fmt"

const semTipo = 100         // sem tipo: vale como int ou float64
const comTipo float64 = 100 // tipada: só float64

func main() {
	fmt.Println(semTipo + 0.5) // 100.5
	fmt.Println(comTipo + 0.5)  // 100.5
}
```

Saída esperada:

```text
100.5
100.5
```

## 5. Conversão de tipos — não existe conversão implícita

```go
package main

import "fmt"

func main() {
	idade := 41
	altura := 1.80

	soma := float64(idade) + altura // conversão explícita int -> float64
	fmt.Println(soma)                // 42.8

	nota := 9.75
	notaInteira := int(nota) // corta a parte decimal: 9
	fmt.Println(notaInteira)
}
```

Saída esperada:

```text
42.8
9
```

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	texto := "42"
	numero, err := strconv.Atoi(texto)
	if err != nil {
		fmt.Println("erro:", err)
		return
	}
	fmt.Println(numero + 1) // 43
}
```

Saída esperada:

```text
43
```

## 6. Erros comuns — estes NÃO compilam

### 6.1 Somar tipos diferentes sem conversão

```go
package main

func main() {
	idade := 41
	altura := 1.80
	soma := idade + altura // ERRO: mismatched types int and float64
	_ = soma
}
```

### 6.2 Variável declarada e não usada

```go
package main

func main() {
	nome := "Franklin" // ERRO: declared and not used: nome
}
```

### 6.3 Redeclarar com := no mesmo escopo

```go
package main

func main() {
	x := 10
	x := 20 // ERRO: no new variables on left side of :=
	_ = x
}
```
