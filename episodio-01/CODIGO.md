# Código — Episódio 1: Por que Go? Instalação e primeiro programa

Fonte dedicada só com código para o NotebookLM (Módulo 1 — Fundamentos).
Subir este arquivo como fonte junto com o roteiro do episódio 1.
Cada bloco abaixo é um slide de código: exibir integralmente, sem resumir.

## 1. Criar o projeto — comandos no terminal

```bash
go version
mkdir ola-go && cd ola-go
go mod init ola-go
go run .
go build -o ola-go
./ola-go
```

## 2. go.mod — o módulo do projeto

```go
module ola-go

go 1.27
```

## 3. main.go — o primeiro programa, completo

```go
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("Olá, Go!")
	fmt.Println("Versão do Go:", runtime.Version())
}
```

Saída esperada:

```text
Olá, Go!
Versão do Go: go1.27.4
```

## 4. main.go — dissecando cada parte

```go
package main // todo programa executável começa com package main
```

```go
import "fmt" // fmt imprime texto no terminal
```

```go
func main() { // ponto de entrada: a execução começa aqui
	fmt.Println("Olá, Go!")
}
```

## 5. Variação — saudação com o nome passado no terminal

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	nome := "mundo"
	if len(os.Args) > 1 {
		nome = os.Args[1]
	}
	fmt.Println("Olá,", nome+"!")
}
```

Comandos:

```bash
go run . Franklin
./ola-go Franklin
```

Saída esperada:

```text
Olá, Franklin!
```

## 6. Erro comum — rodar sem o módulo criado

```bash
go run .
# go: cannot find main module, but found .git/config in ...
# solução: rode go mod init ola-go dentro da pasta do projeto
```
