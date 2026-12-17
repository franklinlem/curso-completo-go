# Código — Episódio 10: Erros como valores

Fonte dedicada só com código para o NotebookLM (Módulo 3 — O jeito Go).
Subir este arquivo como fonte junto com o roteiro do episódio 10.
Cada bloco abaixo é um slide de código: exibir integralmente, sem resumir.
Cada bloco é um programa completo: rode um de cada vez, no projeto ola-go do episódio 1 (troque o main.go ou crie uma pasta por exemplo).
Todos os programas foram testados com Go 1.27.4.

## 1. Em Go, erro é um valor de retorno — não uma exceção

```go
package main

import (
	"errors"
	"fmt"
)

// A função devolve (resultado, erro). Quem chama decide o que fazer.
func dividir(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("divisão por zero")
	}
	return a / b, nil
}

func main() {
	resultado, err := dividir(10, 2)
	if err != nil {
		fmt.Println("erro:", err)
		return
	}
	fmt.Println("resultado:", resultado)

	_, err = dividir(10, 0)
	if err != nil {
		fmt.Println("erro:", err)
	}
}
```

Saída esperada:

```text
resultado: 5
erro: divisão por zero
```

## 2. `fmt.Errorf`: erro com contexto, igual a um `Sprintf`

```go
package main

import "fmt"

func validarIdade(idade int) error {
	if idade < 0 || idade > 130 {
		return fmt.Errorf("idade inválida: %d", idade)
	}
	return nil
}

func main() {
	for _, idade := range []int{30, -5, 200} {
		if err := validarIdade(idade); err != nil {
			fmt.Println("erro:", err)
		} else {
			fmt.Println(idade, "ok")
		}
	}
}
```

Saída esperada:

```text
30 ok
erro: idade inválida: -5
erro: idade inválida: 200
```

## 3. Erro sentinela: uma variável para comparar com `errors.Is`

```go
package main

import (
	"errors"
	"fmt"
)

// Erro sentinela: quem chama compara com errors.Is, não com o texto.
var ErrNaoEncontrado = errors.New("registro não encontrado")

func buscarUsuario(id int) (string, error) {
	if id != 1 {
		return "", ErrNaoEncontrado
	}
	return "Ana", nil
}

func main() {
	nome, err := buscarUsuario(99)
	if errors.Is(err, ErrNaoEncontrado) {
		fmt.Println("tratamento especial: usuário não existe")
	} else if err != nil {
		fmt.Println("outro erro:", err)
	} else {
		fmt.Println("usuário:", nome)
	}
}
```

Saída esperada:

```text
tratamento especial: usuário não existe
```

## 4. `%w` embrulha o erro sem perder a causa original

```go
package main

import (
	"errors"
	"fmt"
)

var ErrSaldoInsuficiente = errors.New("saldo insuficiente")

func sacar(saldo, valor float64) error {
	if valor > saldo {
		return ErrSaldoInsuficiente
	}
	return nil
}

func processarSaque(saldo, valor float64) error {
	if err := sacar(saldo, valor); err != nil {
		// %w guarda o erro original dentro do novo.
		return fmt.Errorf("processar saque de R$ %.2f: %w", valor, err)
	}
	return nil
}

func main() {
	err := processarSaque(100, 250)
	fmt.Println("erro:", err)
	// Mesmo embrulhado, errors.Is encontra a causa.
	fmt.Println("é saldo insuficiente?", errors.Is(err, ErrSaldoInsuficiente))
}
```

Saída esperada:

```text
erro: processar saque de R$ 250.00: saldo insuficiente
é saldo insuficiente? true
```

## 5. Tipo de erro próprio: carregue dados, não só texto

```go
package main

import "fmt"

// Um tipo que implementa Error() string é um erro — com campos extras.
type ErroValidacao struct {
	Campo    string
	Problema string
}

func (e *ErroValidacao) Error() string {
	return fmt.Sprintf("campo %s: %s", e.Campo, e.Problema)
}

func cadastrar(email string) error {
	if email == "" {
		return &ErroValidacao{Campo: "email", Problema: "é obrigatório"}
	}
	return nil
}

func main() {
	if err := cadastrar(""); err != nil {
		fmt.Println("erro:", err)
	}
}
```

Saída esperada:

```text
erro: campo email: é obrigatório
```

## 6. `errors.As`: recuperar o tipo concreto e os campos dele

```go
package main

import (
	"errors"
	"fmt"
)

type ErroValidacao struct {
	Campo    string
	Problema string
}

func (e *ErroValidacao) Error() string {
	return fmt.Sprintf("campo %s: %s", e.Campo, e.Problema)
}

func cadastrar(email string) error {
	if email == "" {
		return fmt.Errorf("cadastro recusado: %w",
			&ErroValidacao{Campo: "email", Problema: "é obrigatório"})
	}
	return nil
}

func main() {
	err := cadastrar("")

	var erroValidacao *ErroValidacao
	if errors.As(err, &erroValidacao) {
		// Aqui temos os campos, não só a mensagem.
		fmt.Println("campo com problema:", erroValidacao.Campo)
		fmt.Println("problema:", erroValidacao.Problema)
	}
}
```

Saída esperada:

```text
campo com problema: email
problema: é obrigatório
```

## 7. `errors.Join`: vários erros de uma vez, sem perder nenhum

```go
package main

import (
	"errors"
	"fmt"
)

func validarFormulario(nome, email string) error {
	var errs []error
	if nome == "" {
		errs = append(errs, errors.New("nome é obrigatório"))
	}
	if email == "" {
		errs = append(errs, errors.New("email é obrigatório"))
	}
	// Join devolve nil se a lista estiver vazia.
	return errors.Join(errs...)
}

func main() {
	err := validarFormulario("", "")
	fmt.Println(err)
	fmt.Println("---")
	fmt.Println("formulário válido?", validarFormulario("Ana", "ana@exemplo.com") == nil)
}
```

Saída esperada:

```text
nome é obrigatório
email é obrigatório
---
formulário válido? true
```

## 8. Erros da biblioteca padrão também se comparam com `errors.Is`

```go
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func main() {
	_, err := os.ReadFile("arquivo-que-nao-existe.txt")
	if errors.Is(err, fs.ErrNotExist) {
		fmt.Println("o arquivo não existe — tratamento especial")
	} else if err != nil {
		fmt.Println("outro erro:", err)
	}
}
```

Saída esperada:

```text
o arquivo não existe — tratamento especial
```

## 9. O padrão Go: trate o erro primeiro, caminho feliz sem indentação

```go
package main

import (
	"errors"
	"fmt"
	"strconv"
)

func precoComDesconto(texto string) (float64, error) {
	preco, err := strconv.ParseFloat(texto, 64)
	if err != nil {
		return 0, fmt.Errorf("preço %q inválido: %w", texto, err)
	}
	if preco < 0 {
		return 0, errors.New("preço não pode ser negativo")
	}
	// Caminho feliz no final, sem else aninhado.
	return preco * 0.9, nil
}

func main() {
	for _, texto := range []string{"100", "abc", "-50"} {
		preco, err := precoComDesconto(texto)
		if err != nil {
			fmt.Println("erro:", err)
			continue
		}
		fmt.Printf("preço final: R$ %.2f\n", preco)
	}
}
```

Saída esperada:

```text
preço final: R$ 90.00
erro: preço "abc" inválido: strconv.ParseFloat: parsing "abc": invalid syntax
erro: preço não pode ser negativo
```

## 10. Projeto do episódio: conta com sentinela, tipo próprio e `%w`

```go
package main

import (
	"errors"
	"fmt"
)

var ErrSaldoInsuficiente = errors.New("saldo insuficiente")

type ErroLimite struct {
	Limite float64
	Valor  float64
}

func (e *ErroLimite) Error() string {
	return fmt.Sprintf("valor R$ %.2f acima do limite de R$ %.2f", e.Valor, e.Limite)
}

type Conta struct {
	Saldo  float64
	Limite float64
}

func (c *Conta) Sacar(valor float64) error {
	if valor > c.Limite {
		return &ErroLimite{Limite: c.Limite, Valor: valor}
	}
	if valor > c.Saldo {
		return fmt.Errorf("sacar R$ %.2f: %w", valor, ErrSaldoInsuficiente)
	}
	c.Saldo -= valor
	return nil
}

func main() {
	conta := &Conta{Saldo: 500, Limite: 400}

	for _, valor := range []float64{200, 500, 350} {
		err := conta.Sacar(valor)
		var erroLimite *ErroLimite
		switch {
		case err == nil:
			fmt.Printf("saque de R$ %.2f ok, saldo R$ %.2f\n", valor, conta.Saldo)
		case errors.As(err, &erroLimite):
			fmt.Println("bloqueado pelo limite:", erroLimite.Limite)
		case errors.Is(err, ErrSaldoInsuficiente):
			fmt.Println("sem saldo para R$", valor)
		default:
			fmt.Println("outro erro:", err)
		}
	}
}
```

Saída esperada:

```text
saque de R$ 200.00 ok, saldo R$ 300.00
bloqueado pelo limite: 400
sem saldo para R$ 350
```

## Erros que não compilam (mostrar o erro na tela)

### Erro 1 — erro não é string: `error` é uma interface

```go
package main

import "fmt"

func main() {
	var err error = "algo deu errado" // string não implementa Error()
	fmt.Println(err)
}
```

Erro do compilador: `cannot use "algo deu errado" (constant of type string) as error value in variable declaration: string does not implement error (missing method Error)`

### Erro 2 — usar `err` fora do escopo do `if`

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	if numero, err := strconv.Atoi("42"); err == nil {
		fmt.Println("número:", numero)
	}
	fmt.Println(err) // err só existe dentro do if
}
```

Erro do compilador: `undefined: err`

### Erro 3 — `errors.As` sem ponteiro para o alvo (panic)

```go
package main

import (
	"errors"
	"fmt"
)

type ErroValidacao struct{ Campo string }

func (e *ErroValidacao) Error() string { return "campo inválido: " + e.Campo }

func main() {
	err := &ErroValidacao{Campo: "email"}

	var alvo *ErroValidacao
	// Errado: falta o & — errors.As precisa de ponteiro para a variável.
	fmt.Println(errors.As(err, alvo))
}
```

Erro em tempo de execução: `panic: errors: target must be a non-nil pointer`
