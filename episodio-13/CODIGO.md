# Código — Episódio 13: Goroutines e channels

Fonte dedicada só com código para o NotebookLM (Módulo 4 — Concorrência, episódio que abre o módulo).
Subir este arquivo como fonte junto com o roteiro do episódio 13.
Cada bloco abaixo é um slide de código: exibir integralmente, sem resumir.
Cada bloco é um programa completo: rode um de cada vez, no projeto ola-go do episódio 1 (troque o main.go ou crie uma pasta por exemplo).
Todos os programas foram testados com Go 1.27.4 (inclusive com o detector de race, `go run -race`).

## 1. Goroutine: `go` na frente da chamada

```go
package main

import (
	"fmt"
	"time"
)

func tarefa(nome string) {
	for i := 1; i <= 3; i++ {
		fmt.Println(nome, i)
		time.Sleep(50 * time.Millisecond)
	}
}

func main() {
	go tarefa("A") // roda em paralelo, sem bloquear
	go tarefa("B")
	time.Sleep(300 * time.Millisecond) // espera improvisada (melhoramos já)
	fmt.Println("fim")
}
```

Saída esperada (A e B intercalados):

```text
A 1
B 1
A 2
B 2
A 3
B 3
fim
```

Goroutine é leve: milhares cabem na memória. Não é thread do sistema operacional — o runtime do Go agenda todas.

## 2. `sync.WaitGroup`: esperar as goroutines terminarem

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func tarefa(nome string, wg *sync.WaitGroup) {
	defer wg.Done() // avisa que terminou, aconteça o que acontecer
	for i := 1; i <= 3; i++ {
		fmt.Println(nome, i)
		time.Sleep(50 * time.Millisecond)
	}
}

func main() {
	var wg sync.WaitGroup
	wg.Add(2) // vou esperar 2 goroutines
	go tarefa("A", &wg)
	go tarefa("B", &wg)
	wg.Wait() // bloqueia até os 2 Done()
	fmt.Println("fim")
}
```

Saída esperada:

```text
A 1
B 1
A 2
B 2
A 3
B 3
fim
```

## 3. Channel sem buffer: enviar e receber se encontram

```go
package main

import "fmt"

func main() {
	ch := make(chan string)

	go func() {
		ch <- "ping" // bloqueia até alguém receber
	}()

	msg := <-ch // bloqueia até alguém enviar
	fmt.Println(msg)
}
```

Saída esperada:

```text
ping
```

"Não comunique compartilhando memória; compartilhe memória comunicando." — provérbio do Go.

## 4. Channel com buffer: fila com capacidade

```go
package main

import "fmt"

func main() {
	buf := make(chan int, 3) // cabem 3 sem bloquear
	buf <- 1
	buf <- 2
	buf <- 3
	fmt.Println(<-buf, <-buf, <-buf)
}
```

Saída esperada:

```text
1 2 3
```

## 5. Fechar o channel e ler com `range`

```go
package main

import "fmt"

func main() {
	numeros := make(chan int)

	go func() {
		for i := 1; i <= 3; i++ {
			numeros <- i
		}
		close(numeros) // quem envia fecha, para avisar que acabou
	}()

	for n := range numeros { // lê até o channel fechar
		fmt.Println("recebido:", n)
	}
}
```

Saída esperada:

```text
recebido: 1
recebido: 2
recebido: 3
```

## 6. `select`: esperar vários channels ao mesmo tempo

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	c1 := make(chan string)
	c2 := make(chan string)

	go func() { time.Sleep(50 * time.Millisecond); c1 <- "um" }()
	go func() { time.Sleep(100 * time.Millisecond); c2 <- "dois" }()

	for i := 0; i < 2; i++ {
		select {
		case msg := <-c1:
			fmt.Println("c1:", msg)
		case msg := <-c2:
			fmt.Println("c2:", msg)
		}
	}
}
```

Saída esperada:

```text
c1: um
c2: dois
```

## 7. Timeout com `select` + `time.After`

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	lento := make(chan string)
	go func() {
		time.Sleep(200 * time.Millisecond)
		lento <- "tarde"
	}()

	select {
	case msg := <-lento:
		fmt.Println(msg)
	case <-time.After(100 * time.Millisecond):
		fmt.Println("timeout!")
	}
}
```

Saída esperada:

```text
timeout!
```

## 8. Worker pool: vários trabalhadores, uma fila de jobs

```go
package main

import "fmt"

func main() {
	jobs := make(chan int, 5)
	resultados := make(chan int, 5)

	for w := 1; w <= 2; w++ { // 2 workers
		go func() {
			for j := range jobs {
				resultados <- j * j
			}
		}()
	}

	for j := 1; j <= 5; j++ {
		jobs <- j
	}
	close(jobs)

	soma := 0
	for i := 0; i < 5; i++ {
		soma += <-resultados
	}
	fmt.Println("soma dos quadrados:", soma)
}
```

Saída esperada:

```text
soma dos quadrados: 55
```

## 9. `sync.Mutex`: quando a memória é compartilhada

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	contador := 0

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock() // só uma goroutine por vez aqui dentro
			contador++
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println("contador:", contador)
}
```

Saída esperada:

```text
contador: 100
```

## 10. Direção de channel e sinal de parada (`done`)

```go
package main

import (
	"fmt"
	"time"
)

// chan<- só envia; <-chan só recebe: o compilador fiscaliza.
func produzir(saida chan<- int) { saida <- 42 }
func consumir(entrada <-chan int) int { return <-entrada }

func main() {
	canal := make(chan int, 1)
	produzir(canal)
	fmt.Println(consumir(canal))

	done := make(chan struct{}) // channel vazio só para sinalizar
	go func() {
		for {
			select {
			case <-done:
				fmt.Println("worker encerrando")
				return
			default:
				time.Sleep(10 * time.Millisecond)
			}
		}
	}()

	time.Sleep(50 * time.Millisecond)
	close(done) // fechar avisa todos os ouvintes de uma vez
	time.Sleep(50 * time.Millisecond)
	fmt.Println("programa encerrado")
}
```

Saída esperada:

```text
42
worker encerrando
programa encerrado
```

---

## Erros comuns (mostrar na tela)

### Erro 1 — Deadlock: enviar sem ninguém para receber

```go
package main

import "fmt"

func main() {
	ch := make(chan int) // sem buffer
	ch <- 42             // bloqueia para sempre: ninguém recebe
	fmt.Println(<-ch)
}
```

Erro em tempo de execução: `fatal error: all goroutines are asleep - deadlock!`

### Erro 2 — Enviar em channel fechado

```go
package main

func main() {
	ch := make(chan int, 1)
	close(ch)
	ch <- 1 // channel fechado não aceita mais envios
}
```

Erro em tempo de execução: `panic: send on closed channel`

Regra: só quem envia fecha, e fecha uma única vez.

### Erro 3 — Data race: contador sem Mutex

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	contador := 0
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			contador++ // várias goroutines ao mesmo tempo: race!
		}()
	}
	wg.Wait()
	fmt.Println(contador) // nem sempre dá 1000
}
```

Com `go run -race`, o detector aponta: `WARNING: DATA RACE`. A correção é o Mutex do bloco 9 — ou mandar os incrementos por um channel.
