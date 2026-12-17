# Código — Episódio 4: Funções, closures e defer

Fonte dedicada só com código para o NotebookLM (Módulo 1 — Fundamentos).
Subir este arquivo como fonte junto com o roteiro do episódio 4.
Cada bloco abaixo é um slide de código: exibir integralmente, sem resumir.
Cada bloco é um programa completo: rode um de cada vez, no projeto ola-go do episódio 1 (troque o main.go ou crie uma pasta por exemplo).

## 1. Função básica — parâmetros e retorno com tipo depois do nome

```go
package main

import "fmt"

func soma(a int, b int) int {
	return a + b
}

func main() {
	resultado := soma(3, 4)
	fmt.Println("3 + 4 =", resultado)
}
```

Saída esperada:

```text
3 + 4 = 7
```

## 2. Parâmetros do mesmo tipo podem ser agrupados

```go
package main

import "fmt"

// a, b int é o mesmo que a int, b int
func areaRetangulo(largura, altura float64) float64 {
	return largura * altura
}

func main() {
	fmt.Println("área:", areaRetangulo(5, 3))
}
```

Saída esperada:

```text
área: 15
```

## 3. Retorno múltiplo — o jeito Go de devolver valor e erro juntos

```go
package main

import "fmt"

func dividir(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("divisão por zero")
	}
	return a / b, nil
}

func main() {
	resultado, err := dividir(10, 4)
	if err != nil {
		fmt.Println("erro:", err)
		return
	}
	fmt.Println("10 / 4 =", resultado)

	_, err = dividir(10, 0)
	fmt.Println("10 / 0, erro:", err)
}
```

Saída esperada:

```text
10 / 4 = 2.5
10 / 0, erro: divisão por zero
```

## 4. Função variádica — número variável de argumentos com ...

```go
package main

import "fmt"

func somarTudo(numeros ...int) int {
	total := 0
	for _, n := range numeros {
		total += n
	}
	return total
}

func main() {
	fmt.Println(somarTudo(1, 2, 3))
	fmt.Println(somarTudo(10, 20, 30, 40))
	fmt.Println(somarTudo()) // zero argumentos também funciona
}
```

Saída esperada:

```text
6
100
0
```

## 5. Função é um valor — pode ser guardada numa variável

```go
package main

import "fmt"

func dobrar(n int) int {
	return n * 2
}

func main() {
	operacao := dobrar // sem parênteses: guarda a função, não chama
	fmt.Println("dobrar 21 =", operacao(21))

	// função anônima, definida e chamada na hora
	quadrado := func(n int) int {
		return n * n
	}
	fmt.Println("quadrado de 9 =", quadrado(9))
}
```

Saída esperada:

```text
dobrar 21 = 42
quadrado de 9 = 81
```

## 6. Closure — a função "lembra" das variáveis de onde foi criada

```go
package main

import "fmt"

func novoContador() func() int {
	contador := 0
	return func() int {
		contador++ // captura e modifica a variável do escopo externo
		return contador
	}
}

func main() {
	contar := novoContador()
	fmt.Println(contar())
	fmt.Println(contar())
	fmt.Println(contar())

	outro := novoContador() // cada closure tem seu próprio contador
	fmt.Println("outro contador:", outro())
}
```

Saída esperada:

```text
1
2
3
outro contador: 1
```

## 7. defer — adia a execução para o fim da função

```go
package main

import "fmt"

func main() {
	defer fmt.Println("3 - executado por último (defer)")
	fmt.Println("1 - início")
	fmt.Println("2 - meio")
	// o defer roda aqui, quando main termina
}
```

Saída esperada:

```text
1 - início
2 - meio
3 - executado por último (defer)
```

## 8. Vários defer: o último registrado é o primeiro a rodar (LIFO)

```go
package main

import "fmt"

func main() {
	defer fmt.Println("primeiro defer registrado")
	defer fmt.Println("segundo defer registrado")
	defer fmt.Println("terceiro defer registrado")
	fmt.Println("corpo da função")
}
```

Saída esperada:

```text
corpo da função
terceiro defer registrado
segundo defer registrado
primeiro defer registrado
```

## 9. panic e recover — recuperar de um erro grave sem derrubar o programa

```go
package main

import "fmt"

func acessar() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recuperado do panic:", r)
		}
	}()

	numeros := []int{10, 20, 30}
	fmt.Println(numeros[5]) // índice fora do slice: panic!
	fmt.Println("esta linha nunca roda")
}

func main() {
	acessar()
	fmt.Println("programa continua vivo")
}
```

Saída esperada:

```text
recuperado do panic: runtime error: index out of range [5] with length 3
programa continua vivo
```

## 10. Projeto do episódio — média com variádica e desconto com closure

```go
package main

import "fmt"

func media(notas ...float64) float64 {
	if len(notas) == 0 {
		return 0
	}
	soma := 0.0
	for _, nota := range notas {
		soma += nota
	}
	return soma / float64(len(notas))
}

func comDesconto(percentual float64) func(float64) float64 {
	return func(preco float64) float64 {
		return preco * (1 - percentual/100)
	}
}

func main() {
	fmt.Println("média do aluno:", media(8, 7.5, 9, 6.5))

	desconto10 := comDesconto(10)
	desconto25 := comDesconto(25)
	fmt.Println("R$ 200 com 10% off: R$", desconto10(200))
	fmt.Println("R$ 200 com 25% off: R$", desconto25(200))
}
```

Saída esperada:

```text
média do aluno: 7.75
R$ 200 com 10% off: R$ 180
R$ 200 com 25% off: R$ 150
```

## Erros que NÃO compilam — mostrar a mensagem do compilador

### Erro 1: esquecer o return numa função que retorna valor

```go
package main

import "fmt"

func soma(a, b int) int {
	resultado := a + b
	fmt.Println(resultado)
	// faltou: return resultado
}

func main() {
	fmt.Println(soma(3, 4))
}
```

Mensagem do compilador: `missing return` — se a função declara retorno, todos os caminhos precisam retornar.

### Erro 2: chamar a função com o número errado de argumentos

```go
package main

import "fmt"

func soma(a, b int) int {
	return a + b
}

func main() {
	fmt.Println(soma(3)) // faltou o segundo argumento
}
```

Mensagem do compilador: `not enough arguments in call to soma` — Go não tem valor padrão de parâmetro; quem chama passa todos.

### Erro 3: usar o retorno múltiplo como se fosse um valor só

```go
package main

import "fmt"

func dividir(a, b float64) (float64, error) {
	return a / b, nil
}

func main() {
	resultado := dividir(10, 4) // dividir retorna DOIS valores
	fmt.Println(resultado)
}
```

Mensagem do compilador: `assignment mismatch: 1 variable but dividir returns 2 values` — retorno múltiplo exige uma variável para cada valor (ou `_` para descartar).
