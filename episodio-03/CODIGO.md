# Código — Episódio 3: Controle de fluxo: if, for e switch

Fonte dedicada só com código para o NotebookLM (Módulo 1 — Fundamentos).
Subir este arquivo como fonte junto com o roteiro do episódio 3.
Cada bloco abaixo é um slide de código: exibir integralmente, sem resumir.
Cada bloco é um programa completo: rode um de cada vez, no projeto ola-go do episódio 1 (troque o main.go ou crie uma pasta por exemplo).

## 1. if / else if / else — sem parênteses, com chaves obrigatórias

```go
package main

import "fmt"

func main() {
	idade := 20

	if idade >= 18 {
		fmt.Println("maior de idade")
	} else if idade >= 16 {
		fmt.Println("pode votar, mas não dirigir")
	} else {
		fmt.Println("menor de idade")
	}
}
```

Saída esperada:

```text
maior de idade
```

## 2. if com inicialização — a variável só existe dentro do if

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	if numero, err := strconv.Atoi("42"); err == nil {
		fmt.Println("converteu:", numero)
	} else {
		fmt.Println("erro:", err)
	}
	// aqui fora, numero e err não existem mais
}
```

Saída esperada:

```text
converteu: 42
```

## 3. for clássico — inicialização, condição e pós-instrução

```go
package main

import "fmt"

func main() {
	soma := 0
	for i := 1; i <= 5; i++ {
		soma += i
		fmt.Println("i =", i, "soma parcial =", soma)
	}
	fmt.Println("soma final:", soma)
}
```

Saída esperada:

```text
i = 1 soma parcial = 1
i = 2 soma parcial = 3
i = 3 soma parcial = 6
i = 4 soma parcial = 10
i = 5 soma parcial = 15
soma final: 15
```

## 4. for é o único laço — ele também faz o papel do while

```go
package main

import "fmt"

func main() {
	contador := 3
	for contador > 0 { // sem inicialização nem pós-instrução: é o "while" do Go
		fmt.Println("contagem:", contador)
		contador--
	}
	fmt.Println("decolou!")
}
```

Saída esperada:

```text
contagem: 3
contagem: 2
contagem: 1
decolou!
```

## 5. break e continue — sair do laço ou pular a iteração

```go
package main

import "fmt"

func main() {
	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			continue // pula os pares
		}
		if i > 7 {
			break // encerra o laço
		}
		fmt.Println("ímpar:", i)
	}
}
```

Saída esperada:

```text
ímpar: 1
ímpar: 3
ímpar: 5
ímpar: 7
```

## 6. switch — sem fallthrough automático, vários valores por case

```go
package main

import "fmt"

func main() {
	dia := "sábado"

	switch dia {
	case "segunda", "terça", "quarta", "quinta", "sexta":
		fmt.Println("dia útil")
	case "sábado", "domingo":
		fmt.Println("fim de semana")
	default:
		fmt.Println("dia inválido")
	}
	// diferente de C/Java: o case NÃO cai para o próximo
}
```

Saída esperada:

```text
fim de semana
```

## 7. switch sem expressão — substitui a escada de if/else if

```go
package main

import "fmt"

func main() {
	nota := 8.5

	switch {
	case nota >= 9:
		fmt.Println("excelente")
	case nota >= 7:
		fmt.Println("aprovado")
	case nota >= 5:
		fmt.Println("recuperação")
	default:
		fmt.Println("reprovado")
	}
}
```

Saída esperada:

```text
aprovado
```

## 8. Projeto do episódio — FizzBuzz

```go
package main

import "fmt"

func main() {
	for i := 1; i <= 15; i++ {
		switch {
		case i%15 == 0:
			fmt.Println("FizzBuzz")
		case i%3 == 0:
			fmt.Println("Fizz")
		case i%5 == 0:
			fmt.Println("Buzz")
		default:
			fmt.Println(i)
		}
	}
}
```

Saída esperada:

```text
1
2
Fizz
4
Buzz
Fizz
7
8
Fizz
Buzz
11
Fizz
13
14
FizzBuzz
```

## 9. Projeto do episódio — menu em CLI com switch

```go
package main

import "fmt"

func main() {
	opcao := 2 // troque o valor e rode de novo

	fmt.Println("1 - Novo vídeo")
	fmt.Println("2 - Listar vídeos")
	fmt.Println("3 - Sair")

	switch opcao {
	case 1:
		fmt.Println("criando vídeo...")
	case 2:
		fmt.Println("listando vídeos...")
	case 3:
		fmt.Println("até logo!")
	default:
		fmt.Println("opção inválida")
	}
}
```

Saída esperada:

```text
1 - Novo vídeo
2 - Listar vídeos
3 - Sair
listando vídeos...
```

## Erros que NÃO compilam — mostrar a mensagem do compilador

### Erro 1: não existe while em Go

```go
package main

import "fmt"

func main() {
	x := 3
	while x > 0 {
		fmt.Println(x)
		x--
	}
}
```

Mensagem do compilador: `syntax error: unexpected name x at end of statement` — o laço do Go é sempre o `for`.

### Erro 2: else na linha seguinte

```go
package main

import "fmt"

func main() {
	x := 10
	if x > 5 {
		fmt.Println("maior")
	}
	else {
		fmt.Println("menor ou igual")
	}
}
```

Mensagem do compilador: `syntax error: unexpected keyword else, expected }` — o `else` tem que ficar na mesma linha da chave que fecha o `if`.

### Erro 3: atribuir em vez de comparar na condição

```go
package main

import "fmt"

func main() {
	x := 0
	if x = 5 {
		fmt.Println("x é 5")
	}
}
```

Mensagem do compilador: `syntax error: cannot use assignment x = 5 as value` — a condição do `if` precisa ser um `bool`; comparação é com `==`.
