# Código — Episódio 14: Context e padrões de concorrência

Fonte dedicada só com código para o NotebookLM (Módulo 4 — Concorrência, fechando o módulo).
Subir este arquivo como fonte junto com o roteiro do episódio 14.
Cada bloco abaixo é um slide de código: exibir integralmente, sem resumir.
Cada bloco é um programa completo: rode um de cada vez, no projeto ola-go do episódio 1 (troque o main.go ou crie uma pasta por exemplo).
Todos os programas foram testados com Go 1.27.4 (inclusive com o detector de race, `go run -race`).

## 1. `context.WithTimeout`: prazo máximo para a operação

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func operacaoLenta(ctx context.Context) (string, error) {
	select {
	case <-time.After(200 * time.Millisecond):
		return "resultado", nil
	case <-ctx.Done(): // o prazo estourou ou cancelaram
		return "", ctx.Err()
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel() // sempre chame o cancel, mesmo com timeout

	_, err := operacaoLenta(ctx)
	fmt.Println("erro:", err)
	fmt.Println("é timeout:", errors.Is(err, context.DeadlineExceeded))
}
```

Saída esperada:

```text
erro: context deadline exceeded
é timeout: true
```

## 2. `context.WithCancel`: cancelar quando quiser

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func operacaoLenta(ctx context.Context) (string, error) {
	select {
	case <-time.After(200 * time.Millisecond):
		return "resultado", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel() // cancela de fora, a qualquer momento
	}()

	_, err := operacaoLenta(ctx)
	fmt.Println("erro:", err)
	fmt.Println("é cancelado:", errors.Is(err, context.Canceled))
}
```

Saída esperada:

```text
erro: context canceled
é cancelado: true
```

## 3. Worker que escuta o context (padrão do servidor)

```go
package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				fmt.Println("worker parando:", ctx.Err())
				return
			default:
				// trabalho em andamento...
				time.Sleep(10 * time.Millisecond)
			}
		}
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()  // sinal de parada
	wg.Wait() // espera o worker encerrar de verdade
	fmt.Println("encerramento limpo")
}
```

Saída esperada:

```text
worker parando: context canceled
encerramento limpo
```

## 4. Pipeline: estágios ligados por channels

```go
package main

import (
	"context"
	"fmt"
)

func gerar(ctx context.Context, nums ...int) <-chan int {
	saida := make(chan int)
	go func() {
		defer close(saida)
		for _, n := range nums {
			select {
			case saida <- n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return saida
}

func quadrado(ctx context.Context, entrada <-chan int) <-chan int {
	saida := make(chan int)
	go func() {
		defer close(saida)
		for n := range entrada {
			select {
			case saida <- n * n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return saida
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for q := range quadrado(ctx, gerar(ctx, 1, 2, 3, 4)) {
		fmt.Println("quadrado:", q)
	}
}
```

Saída esperada:

```text
quadrado: 1
quadrado: 4
quadrado: 9
quadrado: 16
```

## 5. Fan-out / fan-in: distribuir e reunir

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	jobs := make(chan int)
	go func() {
		for i := 1; i <= 6; i++ {
			jobs <- i
		}
		close(jobs)
	}()

	resultados := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < 3; w++ { // fan-out: 3 workers no mesmo channel
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				resultados <- j * 10
			}
		}()
	}

	go func() { // fan-in: fecha quando todos terminam
		wg.Wait()
		close(resultados)
	}()

	soma := 0
	for r := range resultados {
		soma += r
	}
	fmt.Println("soma:", soma)
}
```

Saída esperada:

```text
soma: 210
```

## 6. Primeiro erro cancela os outros (ideia do errgroup)

```go
package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	var mu sync.Mutex
	var primeiroErro error

	duracoes := []time.Duration{50 * time.Millisecond, 200 * time.Millisecond, 200 * time.Millisecond}
	for i, d := range duracoes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case <-time.After(d):
				if i == 0 { // a primeira tarefa falha
					mu.Lock()
					if primeiroErro == nil {
						primeiroErro = fmt.Errorf("tarefa %d falhou", i)
					}
					mu.Unlock()
					cancel() // derruba as outras
				}
			case <-ctx.Done():
				fmt.Printf("tarefa %d cancelada\n", i)
			}
		}()
	}
	wg.Wait()
	fmt.Println("erro final:", primeiroErro)
}
```

Saída esperada:

```text
tarefa 1 cancelada
tarefa 2 cancelada
erro final: tarefa 0 falhou
```

Na prática, o pacote `golang.org/x/sync/errgroup` faz isso pronto: `errgroup.WithContext` + `g.Go(...)` + `g.Wait()`.

## 7. Semáforo: limitar quantas goroutines rodam juntas

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	sem := make(chan struct{}, 2) // só 2 por vez

	var wg sync.WaitGroup
	for i := 1; i <= 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{} // pega uma vaga (bloqueia se lotado)
			fmt.Println("executando", i)
			time.Sleep(30 * time.Millisecond)
			<-sem // devolve a vaga
		}()
	}
	wg.Wait()
	fmt.Println("todas terminaram")
}
```

Saída esperada (ordem pode variar, mas sempre 2 por vez):

```text
executando 2
executando 4
executando 1
executando 3
todas terminaram
```

## 8. Context com valor: só para dados da requisição

```go
package main

import (
	"context"
	"fmt"
)

type chave string // tipo próprio evita colisão de chaves

func main() {
	ctx := context.WithValue(context.Background(), chave("requestID"), "abc-123")

	// em qualquer função que receba o ctx:
	fmt.Println("requestID:", ctx.Value(chave("requestID")))
}
```

Saída esperada:

```text
requestID: abc-123
```

Regra: valor no context é para metadado da requisição (request ID, usuário autenticado) — nunca para parâmetro opcional de função. Parâmetro vai na assinatura.

---

## Erros comuns (mostrar na tela)

### Erro 1 — Guardar context em struct

```go
package main

import "context"

type Servico struct {
	ctx context.Context // ERRADO: context não se guarda
}

func main() {}
```

O certo: context é o **primeiro parâmetro** de cada função — `func (s *Servico) Buscar(ctx context.Context, id int)`. Quem chama decide o prazo e o cancelamento.

### Erro 2 — Esquecer o `defer cancel()`

```go
package main

import (
	"context"
	"time"
)

func main() {
	ctx, _ := context.WithTimeout(context.Background(), time.Second)
	_ = ctx
	// sem chamar o cancel, os recursos do context
	// ficam presos até o timeout estourar: vazamento.
}
```

O `go vet` aponta: `the cancel function returned by context.WithTimeout should be called, not discarded`. Sempre `ctx, cancel := ...; defer cancel()`.

### Erro 3 — Goroutine vazada: ninguém lê o channel

```go
package main

import "fmt"

func main() {
	resultados := make(chan int) // sem buffer
	go func() {
		resultados <- 42 // bloqueia para sempre se ninguém ler
	}()
	fmt.Println("main terminou sem ler")
}
```

A goroutine fica presa no envio — vazamento silencioso. Correções: channel com buffer (`make(chan int, 1)`), ler o resultado, ou enviar com `select` + `ctx.Done()` como no pipeline do bloco 4.
