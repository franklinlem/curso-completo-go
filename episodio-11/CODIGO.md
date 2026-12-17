# Código — Episódio 11: Pacotes e módulos

Fonte dedicada só com código para o NotebookLM (Módulo 3 — O jeito Go).
Subir este arquivo como fonte junto com o roteiro do episódio 11.
Cada bloco abaixo é um slide de código: exibir integralmente, sem resumir.
Neste episódio os exemplos usam vários arquivos: crie a estrutura de pastas indicada em cada bloco e rode `go run .` na raiz do projeto.
Todos os programas foram testados com Go 1.27.4.

## 1. Todo projeto Go é um módulo: o arquivo `go.mod`

```text
$ go mod init exemplo.com/curso
go: creating new go.mod: module exemplo.com/curso
```

```text
// go.mod — a identidade do projeto
module exemplo.com/curso

go 1.27.4
```

O caminho do módulo (`exemplo.com/curso`) é o prefixo de todos os imports internos. Não precisa ser um site de verdade, mas por convenção usa-se o endereço do repositório.

## 2. Criando seu primeiro pacote: uma pasta, um pacote

Estrutura do projeto:

```text
curso/
├── go.mod
├── main.go
└── geometria/
    └── area.go
```

```go
// geometria/area.go
package geometria

import "math"

// Pi exportado: começa com maiúscula, outros pacotes enxergam.
const Pi = math.Pi

// fatorInterno NÃO é exportado: só o pacote geometria usa.
const fatorInterno = 1.0

func AreaCirculo(raio float64) float64 {
	return Pi * raio * raio * fatorInterno
}

func AreaRetangulo(base, altura float64) float64 {
	return base * altura
}
```

```go
// main.go
package main

import (
	"fmt"

	"exemplo.com/curso/geometria"
)

func main() {
	fmt.Printf("área do círculo: %.2f\n", geometria.AreaCirculo(2))
	fmt.Println("área do retângulo:", geometria.AreaRetangulo(3, 4))
}
```

Saída esperada:

```text
área do círculo: 12.57
área do retângulo: 12
```

## 3. Maiúscula exporta, minúscula esconde — sem `public`/`private`

```go
package geometria

// Exportado: visível fora do pacote.
func AreaCirculo(raio float64) float64 { /* ... */ }

// Não exportado: só dentro do pacote geometria.
func validarRaio(raio float64) bool { /* ... */ }
```

Em Go não existem palavras-chave `public` e `private`: a primeira letra do nome decide. Vale para funções, tipos, constantes, variáveis e campos de struct.

## 4. `init()`: código que roda antes do `main()`

```go
package main

import "fmt"

func init() {
	fmt.Println("init do main: roda antes do main()")
}

func main() {
	fmt.Println("main rodando")
}
```

Saída esperada:

```text
init do main: roda antes do main()
main rodando
```

Cada pacote pode ter vários `init()`. Eles rodam na ordem das dependências: primeiro os pacotes importados, depois o `main`. Use para registrar drivers e validar configuração — sem abusar.

## 5. Alias de import: outro nome para o pacote

```go
package main

import (
	f "fmt" // alias: dentro deste arquivo, fmt se chama f
)

func main() {
	f.Println("com alias f")
}
```

Saída esperada:

```text
com alias f
```

Útil quando dois pacotes têm o mesmo nome (ex.: `math/rand` e `crypto/rand`).

## 6. Blank import `_`: importar só pelo efeito colateral

```go
package main

import (
	"fmt"
	_ "net/http/pprof" // só roda o init() do pacote
)

func main() {
	fmt.Println("pprof registrado via init()")
}
```

O `_` diz ao compilador: "importo, mas não uso o nome". É assim que drivers de banco se registram: `_ "github.com/lib/pq"`.

## 7. Dot import `.`: sem prefixo (conheça, mas evite)

```go
package main

import (
	"fmt"
	. "strings" // dot import: funções entram no escopo local
)

func main() {
	fmt.Println(ToUpper("sem prefixo"))
}
```

Saída esperada:

```text
SEM PREFIXO
```

Funciona, mas esconde de onde cada nome veio. A comunidade Go evita; aparece mais em testes.

## 8. `internal/`: pacote privado do seu módulo

Estrutura:

```text
curso/
├── go.mod
├── main.go
└── internal/
    └── segredo/
        └── segredo.go
```

```go
// internal/segredo/segredo.go
package segredo

func Mensagem() string {
	return "só quem está dentro do módulo me importa"
}
```

```go
// main.go
package main

import (
	"fmt"

	"exemplo.com/curso/internal/segredo"
)

func main() {
	fmt.Println(segredo.Mensagem())
}
```

Saída esperada:

```text
só quem está dentro do módulo me importa
```

Qualquer pacote dentro de `internal/` só pode ser importado por código do mesmo módulo. Outro projeto que tentar importar recebe erro do compilador. É a fronteira oficial de privacidade do Go.

## 9. Dependências externas: `go get`, `go.mod` e `go.sum`

```text
$ go get github.com/google/uuid@v1.6.0
go: downloading github.com/google/uuid v1.6.0
go: added github.com/google/uuid v1.6.0
```

```text
// go.mod depois do go get
module exemplo.com/curso

go 1.27.4

require github.com/google/uuid v1.6.0
```

O `go.sum` guarda os hashes de cada dependência: se o código baixar diferente do esperado, o Go recusa. `go mod tidy` limpa o que não é mais usado e adiciona o que falta. Versões seguem versionamento semântico: `v1.6.0` = maior.menor.correção.

## 10. Inspecionando o módulo: `go list`

```text
$ go list -m
exemplo.com/curso

$ go list ./...
exemplo.com/curso
exemplo.com/curso/geometria
exemplo.com/curso/internal/segredo
```

`go list -m all` mostra também todas as dependências. `./...` significa "este pacote e todos abaixo dele" — o mesmo padrão vale para `go test ./...` e `go build ./...`.

---

## Erros comuns (mostrar na tela)

### Erro 1 — Import não usado

```go
package main

import "os" // importado, mas nunca usado

func main() {}
```

Erro do compilador: `"os" imported and not used`

Em Go, import sobrando é erro, não aviso. O `goimports` remove sozinho ao salvar.

### Erro 2 — Usar nome não exportado de outro pacote

```go
package main

import (
	"fmt"

	"exemplo.com/curso/geometria"
)

func main() {
	fmt.Println(geometria.fatorInterno) // minúscula = privado
}
```

Erro do compilador: `undefined: geometria.fatorInterno`

### Erro 3 — Ciclo de import

```go
// pacote a importa o pacote b
package a

import "exemplo.com/ciclo/b"

var _ = b.B

const A = 1
```

```go
// pacote b importa o pacote a de volta
package b

import "exemplo.com/ciclo/a"

var _ = a.A

const B = 2
```

Erro do compilador: `import cycle not allowed`

Go proíbe ciclos: se dois pacotes precisam um do outro, o desenho está errado — extraia o que é comum para um terceiro pacote.
