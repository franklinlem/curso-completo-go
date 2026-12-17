# Código — Episódio 9: Interfaces e duck typing

Fonte dedicada só com código para o NotebookLM (Módulo 3 — O jeito Go, episódio que abre o módulo).
Subir este arquivo como fonte junto com o roteiro do episódio 9.
Cada bloco abaixo é um slide de código: exibir integralmente, sem resumir.
Cada bloco é um programa completo: rode um de cada vez, no projeto ola-go do episódio 1 (troque o main.go ou crie uma pasta por exemplo).

## 1. Interface é um contrato de métodos: quem tem o método, satisfaz

```go
package main

import (
	"fmt"
	"math"
)

// A interface só declara O QUE fazer, não COMO.
type Forma interface {
	Area() float64
}

type Circulo struct{ Raio float64 }

func (c Circulo) Area() float64 { return math.Pi * c.Raio * c.Raio }

type Retangulo struct{ Largura, Altura float64 }

func (r Retangulo) Area() float64 { return r.Largura * r.Altura }

func imprimirArea(f Forma) {
	fmt.Printf("área: %.2f\n", f.Area())
}

func main() {
	imprimirArea(Circulo{Raio: 2})
	imprimirArea(Retangulo{Largura: 3, Altura: 4})
}
```

Saída esperada:

```text
área: 12.57
área: 12.00
```

## 2. Duck typing: não existe `implements` — satisfazer é implícito

```go
package main

import "fmt"

type Notificador interface {
	Enviar(mensagem string)
}

// Nenhum dos tipos abaixo declara que implementa Notificador.
// Basta ter o método Enviar com a mesma assinatura.
type Email struct{ Endereco string }

func (e Email) Enviar(mensagem string) {
	fmt.Printf("e-mail para %s: %s\n", e.Endereco, mensagem)
}

type SMS struct{ Numero string }

func (s SMS) Enviar(mensagem string) {
	fmt.Printf("SMS para %s: %s\n", s.Numero, mensagem)
}

func avisar(n Notificador) {
	n.Enviar("seu pedido saiu para entrega")
}

func main() {
	avisar(Email{Endereco: "ana@exemplo.com"})
	avisar(SMS{Numero: "16999990000"})
}
```

Saída esperada:

```text
e-mail para ana@exemplo.com: seu pedido saiu para entrega
SMS para 16999990000: seu pedido saiu para entrega
```

## 3. `io.Writer`: a interface de um método só que está em tudo

```go
package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

// fmt.Fprintf escreve em qualquer io.Writer:
// arquivo, rede, buffer em memória...
func escreverRelatorio(w io.Writer) {
	fmt.Fprintln(w, "relatório do dia")
	fmt.Fprintln(w, "vendas: 42")
}

func main() {
	var buf bytes.Buffer
	escreverRelatorio(&buf)
	fmt.Print("no buffer:\n", buf.String())

	var sb strings.Builder
	escreverRelatorio(&sb)
	fmt.Print("no builder:\n", sb.String())
}
```

Saída esperada:

```text
no buffer:
relatório do dia
vendas: 42
no builder:
relatório do dia
vendas: 42
```

## 4. `any`: a interface vazia aceita qualquer tipo

```go
package main

import "fmt"

func descrever(v any) {
	fmt.Printf("valor: %v (tipo %T)\n", v, v)
}

func main() {
	descrever(42)
	descrever("gopher")
	descrever(3.14)
	descrever(true)
}
```

Saída esperada:

```text
valor: 42 (tipo int)
valor: gopher (tipo string)
valor: 3.14 (tipo float64)
valor: true (tipo bool)
```

## 5. Type assertion com `ok`: recuperar o tipo concreto sem panic

```go
package main

import "fmt"

func main() {
	var v any = "curso de Go"

	// Forma segura: o segundo retorno diz se deu certo.
	texto, ok := v.(string)
	fmt.Println("é string?", ok, "-", texto)

	numero, ok := v.(int)
	fmt.Println("é int?", ok, "-", numero) // zero value quando não é
}
```

Saída esperada:

```text
é string? true - curso de Go
é int? false - 0
```

## 6. Type switch: um `switch` pelo tipo dinâmico

```go
package main

import "fmt"

func classificar(v any) {
	switch valor := v.(type) {
	case int:
		fmt.Println("inteiro:", valor*2)
	case string:
		fmt.Println("texto com", len(valor), "bytes")
	case []int:
		fmt.Println("slice com", len(valor), "itens")
	default:
		fmt.Printf("outro tipo: %T\n", v)
	}
}

func main() {
	classificar(21)
	classificar("gopher")
	classificar([]int{1, 2, 3})
	classificar(3.14)
}
```

Saída esperada:

```text
inteiro: 42
texto com 6 bytes
slice com 3 itens
outro tipo: float64
```

## 7. `fmt.Stringer`: implemente `String()` e o `fmt` usa sozinho

```go
package main

import "fmt"

type Temperatura struct{ Celsius float64 }

// Com o método String(), %v e Println chamam ele automaticamente.
func (t Temperatura) String() string {
	return fmt.Sprintf("%.1f°C", t.Celsius)
}

func main() {
	hoje := Temperatura{Celsius: 28.5}
	fmt.Println("temperatura:", hoje)
	fmt.Printf("formatada: %v\n", hoje)
}
```

Saída esperada:

```text
temperatura: 28.5°C
formatada: 28.5°C
```

## 8. Mock sem framework: interface pequena torna o código testável

```go
package main

import "fmt"

// A dependência é uma interface de um método só.
type Enviador interface {
	Enviar(destino, mensagem string) error
}

type ServicoBoasVindas struct {
	Enviador Enviador
}

func (s ServicoBoasVindas) Cadastrar(nome, email string) {
	_ = s.Enviador.Enviar(email, "bem-vindo(a), "+nome+"!")
}

// No teste, um mock simples guarda o que foi enviado.
type EnviadorMock struct {
	UltimoDestino  string
	UltimaMensagem string
}

func (m *EnviadorMock) Enviar(destino, mensagem string) error {
	m.UltimoDestino = destino
	m.UltimaMensagem = mensagem
	return nil
}

func main() {
	mock := &EnviadorMock{}
	servico := ServicoBoasVindas{Enviador: mock}

	servico.Cadastrar("Ana", "ana@exemplo.com")

	fmt.Println("destino:", mock.UltimoDestino)
	fmt.Println("mensagem:", mock.UltimaMensagem)
}
```

Saída esperada:

```text
destino: ana@exemplo.com
mensagem: bem-vindo(a), Ana!
```

## 9. Interface embutida: compor interfaces pequenas em uma maior

```go
package main

import "fmt"

type Leitor interface {
	Ler() string
}

type Escritor interface {
	Escrever(texto string)
}

// Embutir interfaces soma os métodos: é assim que nasce o io.ReadWriter.
type LeitorEscritor interface {
	Leitor
	Escritor
}

type Diario struct{ conteudo string }

func (d *Diario) Ler() string          { return d.conteudo }
func (d *Diario) Escrever(texto string) { d.conteudo += texto }

func usar(le LeitorEscritor) {
	le.Escrever("primeira página")
	fmt.Println(le.Ler())
}

func main() {
	usar(&Diario{})
}
```

Saída esperada:

```text
primeira página
```

## 10. Projeto do episódio: pagamentos com Pix, cartão e boleto

```go
package main

import "fmt"

type Pagamento interface {
	Pagar(valor float64) string
}

type Pix struct{ Chave string }

func (p Pix) Pagar(valor float64) string {
	return fmt.Sprintf("Pix de R$ %.2f para %s", valor, p.Chave)
}

type Cartao struct{ UltimosDigitos string }

func (c Cartao) Pagar(valor float64) string {
	return fmt.Sprintf("cartão final %s: R$ %.2f", c.UltimosDigitos, valor)
}

type Boleto struct{ Codigo string }

func (b Boleto) Pagar(valor float64) string {
	return fmt.Sprintf("boleto %s de R$ %.2f", b.Codigo, valor)
}

func main() {
	// Um slice da interface guarda tipos concretos diferentes.
	pagamentos := []Pagamento{
		Pix{Chave: "ana@exemplo.com"},
		Cartao{UltimosDigitos: "1234"},
		Boleto{Codigo: "23793.38128"},
	}
	valores := []float64{199.90, 89.90, 49.90}

	total := 0.0
	for i, p := range pagamentos {
		fmt.Println(p.Pagar(valores[i]))
		total += valores[i]
	}
	fmt.Printf("Total: R$ %.2f\n", total)
}
```

Saída esperada:

```text
Pix de R$ 199.90 para ana@exemplo.com
cartão final 1234: R$ 89.90
boleto 23793.38128 de R$ 49.90
Total: R$ 339.70
```

## Erros que não compilam (mostrar o erro na tela)

### Erro 1 — tipo sem o método não satisfaz a interface

```go
package main

import "fmt"

type Forma interface{ Area() float64 }

type Triangulo struct{ Base, Altura float64 }

// Faltou implementar Area() no Triangulo.

func main() {
	var f Forma = Triangulo{Base: 3, Altura: 4}
	fmt.Println(f.Area())
}
```

Erro do compilador: `cannot use Triangulo{…} (value of struct type Triangulo) as Forma value in variable declaration: Triangulo does not implement Forma (missing method Area)`

### Erro 2 — chamar método que não está na interface

```go
package main

import "fmt"

type Notificador interface{ Enviar(mensagem string) }

type Email struct{ Endereco string }

func (e Email) Enviar(mensagem string) { fmt.Println("enviando:", mensagem) }
func (e Email) Assunto() string        { return "novidades" }

func main() {
	var n Notificador = Email{Endereco: "ana@exemplo.com"}
	n.Enviar("olá")
	fmt.Println(n.Assunto()) // Assunto existe no Email, mas não na interface
}
```

Erro do compilador: `n.Assunto undefined (type Notificador has no field or method Assunto)`

### Erro 3 — type assertion sem `ok` com o tipo errado (panic)

```go
package main

import "fmt"

func main() {
	var v any = "curso de Go"
	numero := v.(int) // v guarda uma string, não um int
	fmt.Println(numero)
}
```

Erro em tempo de execução: `panic: interface conversion: interface {} is string, not int`
