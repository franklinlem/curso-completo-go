# Código — Episódio 15: Testes, benchmarks e fuzzing

Fonte dedicada só com código para o NotebookLM (Módulo 5 — Na prática, episódio que abre o módulo).
Subir este arquivo como fonte junto com o roteiro do episódio 15.
Cada bloco abaixo é um slide de código: exibir integralmente, sem resumir.
Neste episódio são dois arquivos no mesmo pacote: `calculadora.go` e `calculadora_test.go`. Rode com `go test -v`, `go test -bench=. -run='^$'`, `go test -fuzz=FuzzInverte -fuzztime=10s` e `go test -cover`.
Todos os programas foram testados com Go 1.27.4.

## 1. O código que vamos testar (`calculadora.go`)

```go
package calculadora

import (
	"errors"
	"strings"
)

func Soma(a, b int) int { return a + b }

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("divisão por zero")
	}
	return a / b, nil
}

func Inverte(s string) string {
	runas := []rune(s)
	for i, j := 0, len(runas)-1; i < j; i, j = i+1, j-1 {
		runas[i], runas[j] = runas[j], runas[i]
	}
	return string(runas)
}

func Repete(s string, n int) string {
	return strings.Repeat(s, n)
}
```

## 2. Primeiro teste (`calculadora_test.go`)

```go
package calculadora

import "testing"

func TestSoma(t *testing.T) {
	got := Soma(2, 3)
	want := 5
	if got != want {
		t.Errorf("Soma(2, 3) = %d, queria %d", got, want)
	}
}
```

Saída de `go test -v`:

```text
=== RUN   TestSoma
--- PASS: TestSoma (0.00s)
PASS
```

Arquivo termina em `_test.go`, função começa com `Test` e recebe `*testing.T`. Sem framework externo: é a biblioteca padrão.

## 3. Teste em tabela (table-driven) com subtestes

```go
package calculadora

import "testing"

func TestSomaTabela(t *testing.T) {
	testes := []struct {
		nome string
		a, b int
		want int
	}{
		{"positivos", 2, 3, 5},
		{"negativos", -2, -3, -5},
		{"zero", 0, 0, 0},
		{"mistos", -5, 5, 0},
	}
	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			if got := Soma(tt.a, tt.b); got != tt.want {
				t.Errorf("Soma(%d, %d) = %d, queria %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
```

Saída de `go test -v`:

```text
=== RUN   TestSomaTabela/positivos
=== RUN   TestSomaTabela/negativos
=== RUN   TestSomaTabela/zero
=== RUN   TestSomaTabela/mistos
--- PASS: TestSomaTabela (0.00s)
```

## 4. Testando erro: `t.Fatalf` para, `t.Errorf` continua

```go
package calculadora

import "testing"

func TestDivide(t *testing.T) {
	got, err := Divide(10, 2)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err) // para o teste aqui
	}
	if got != 5 {
		t.Errorf("Divide(10, 2) = %v, queria 5", got)
	}

	if _, err := Divide(10, 0); err == nil {
		t.Error("Divide(10, 0) deveria dar erro")
	}
}
```

Saída de `go test -v`:

```text
=== RUN   TestDivide
--- PASS: TestDivide (0.00s)
```

## 5. Example: documentação que o `go test` executa

```go
package calculadora

import "fmt"

func ExampleSoma() {
	fmt.Println(Soma(2, 3))
	// Output: 5
}
```

Saída de `go test -v`:

```text
=== RUN   ExampleSoma
--- PASS: ExampleSoma (0.00s)
```

O comentário `// Output:` é conferido de verdade — e o exemplo aparece na documentação do pacote.

## 6. Benchmark: medindo performance

```go
package calculadora

import "testing"

func BenchmarkRepete(b *testing.B) {
	for i := 0; i < b.N; i++ { // o go test escolhe o N
		Repete("go", 100)
	}
}
```

Saída de `go test -bench=. -run='^$'`:

```text
BenchmarkRepete-4   	10797388	       129.8 ns/op
PASS
```

Quase 11 milhões de execuções, ~130 nanossegundos cada. O `-4` é o número de núcleos usados.

## 7. Fuzzing: o Go gerando entradas malucas

```go
package calculadora

import (
	"testing"
	"unicode/utf8"
)

func FuzzInverte(f *testing.F) {
	f.Add("golang") // sementes iniciais
	f.Add("ação")
	f.Fuzz(func(t *testing.T, s string) {
		if !utf8.ValidString(s) {
			t.Skip() // texto inválido não sobrevive à conversão para []rune
		}
		dupla := Inverte(Inverte(s))
		if dupla != s {
			t.Errorf("Inverte duas vezes = %q, queria %q", dupla, s)
		}
	})
}
```

Saída de `go test -fuzz=FuzzInverte -fuzztime=10s`:

```text
fuzz: elapsed: 10s, execs: 46658, new interesting: 35 (total: 37)
PASS
```

Detalhe real deste episódio: sem o `utf8.ValidString`, o fuzzing **achou o bug em segundos** — strings com bytes inválidos não voltam iguais depois de passar por `[]rune`. É assim que fuzzing paga o investimento.

## 8. Cobertura: quanto do código os testes exercitam

```text
$ go test -cover ./...
ok  	exemplo.com/calculadora	0.004s	coverage: 88.9% of statements
```

Para ver linha a linha no navegador:

```text
$ go test -coverprofile=cobertura.out ./...
$ go tool cover -html=cobertura.out
```

---

## Erros comuns (mostrar na tela)

### Erro 1 — Nome de arquivo ou função fora do padrão

```go
// arquivo: calculadora_teste.go  ← nome errado, go test ignora
package calculadora

import "testing"

func somaTest(t *testing.T) {} // nome errado: não começa com Test
```

Regras: arquivo termina em `_test.go`; função é `TestXxx(t *testing.T)`, `BenchmarkXxx(b *testing.B)`, `FuzzXxx(f *testing.F)` ou `ExampleXxx()`.

### Erro 2 — Mensagem de falha que não ajuda

```go
package calculadora

import "testing"

func TestSomaRuim(t *testing.T) {
	if Soma(2, 3) != 6 {
		t.Error("falhou") // falhou o quê? com quais valores?
	}
}
```

Mensagem boa mostra entrada, obtido e esperado: `Soma(2, 3) = 5, queria 6`. Daqui a seis meses, é ela que salva.

### Erro 3 — Benchmark com trabalho dentro do loop errado

```go
package calculadora

import "testing"

func BenchmarkErrado(b *testing.B) {
	for i := 0; i < b.N; i++ {
		texto := Repete("go", 100) // ok
		_ = texto
		b.ResetTimer() // ERRADO aqui dentro: zera o relógio toda volta
	}
}
```

`b.ResetTimer()` vai **antes** do loop, depois da preparação. Dentro do loop, o benchmark mente — e benchmark que mente é pior que nenhum.
