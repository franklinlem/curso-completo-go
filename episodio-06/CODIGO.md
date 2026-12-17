# Código — Episódio 6: Strings, bytes e runes

Fonte dedicada só com código para o NotebookLM (Módulo 2 — Dados).
Subir este arquivo como fonte junto com o roteiro do episódio 6.
Cada bloco abaixo é um slide de código: exibir integralmente, sem resumir.
Cada bloco é um programa completo: rode um de cada vez, no projeto ola-go do episódio 1 (troque o main.go ou crie uma pasta por exemplo).

## 1. `len` conta bytes, não letras

```go
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	palavra := "programação" // ç e ã ocupam 2 bytes cada em UTF-8

	fmt.Println("texto:", palavra)
	fmt.Println("bytes (len):", len(palavra))
	fmt.Println("letras (runes):", utf8.RuneCountInString(palavra))
}
```

Saída esperada:

```text
texto: programação
bytes (len): 13
letras (runes): 11
```

## 2. `range` entrega runes — e o índice é em bytes

```go
package main

import "fmt"

func main() {
	for indice, letra := range "ação" {
		fmt.Printf("byte %d: %c (U+%04X)\n", indice, letra, letra)
	}
}
```

Saída esperada:

```text
byte 0: a (U+0061)
byte 1: ç (U+00E7)
byte 3: ã (U+00E3)
byte 5: o (U+006F)
```

## 3. Inverter texto sem quebrar acentos: converta para `[]rune`

```go
package main

import "fmt"

func inverter(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func main() {
	fmt.Println(inverter("ação"))
	fmt.Println(inverter("Go é rápido"))
}
```

Saída esperada:

```text
oãça
odipár é oG
```

## 4. String é imutável; `[]byte` é a cópia editável

```go
package main

import "fmt"

func main() {
	original := "golang"

	bytes := []byte(original) // cópia mutável
	bytes[0] = 'G'

	fmt.Println("original:", original)
	fmt.Println("editada: ", string(bytes))
}
```

Saída esperada:

```text
original: golang
editada:  Golang
```

## 5. Pacote `strings`: buscar, trocar e mudar caixa

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	frase := "Go é simples, Go é rápido"

	fmt.Println("contém 'simples'?", strings.Contains(frase, "simples"))
	fmt.Println("começa com 'Go'?", strings.HasPrefix(frase, "Go"))
	fmt.Println(strings.ReplaceAll(frase, "Go", "Golang"))
	fmt.Println(strings.ToUpper("ação"))
}
```

Saída esperada:

```text
contém 'simples'? true
começa com 'Go'? true
Golang é simples, Golang é rápido
AÇÃO
```

## 6. `Split`, `Fields` e `Join` — quebrar e remontar

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	csv := "ana,bruno,carla"
	nomes := strings.Split(csv, ",")
	fmt.Println("nomes:", nomes)

	palavras := strings.Fields("  go   é   simples  ") // ignora espaços extras
	fmt.Println("palavras:", palavras)
	fmt.Println("remontado:", strings.Join(palavras, "-"))
}
```

Saída esperada:

```text
nomes: [ana bruno carla]
palavras: [go é simples]
remontado: go-é-simples
```

## 7. `strings.Builder` — montar texto sem desperdiçar memória

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	var b strings.Builder // concatenar com + num loop cria uma string nova a cada volta

	for i := 1; i <= 3; i++ {
		fmt.Fprintf(&b, "item %d; ", i)
	}

	fmt.Println(b.String())
	fmt.Println("tamanho:", b.Len())
}
```

Saída esperada:

```text
item 1; item 2; item 3; 
tamanho: 24
```

## 8. `strconv` — número vira texto e texto vira número

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	idade, err := strconv.Atoi("30") // texto -> int, com erro se não for número
	if err != nil {
		fmt.Println("erro:", err)
		return
	}

	preco, _ := strconv.ParseFloat("19.90", 64)

	fmt.Println("idade + 1:", idade+1)
	fmt.Println("idade como texto:", strconv.Itoa(idade))
	fmt.Println("preço formatado:", strconv.FormatFloat(preco, 'f', 2, 64))
}
```

Saída esperada:

```text
idade + 1: 31
idade como texto: 30
preço formatado: 19.90
```

## 9. `utf8.DecodeRuneInString` — ler uma letra e saber quantos bytes ela usa

```go
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	texto := "çedilha"

	letra, tamanho := utf8.DecodeRuneInString(texto)
	fmt.Printf("primeira letra: %c, ocupa %d bytes\n", letra, tamanho)
	fmt.Println("UTF-8 válido?", utf8.ValidString(texto))
	fmt.Println("bytes inválidos são válidos?", utf8.ValidString("\xff\xfe"))
}
```

Saída esperada:

```text
primeira letra: ç, ocupa 2 bytes
UTF-8 válido? true
bytes inválidos são válidos? false
```

## 10. Projeto do episódio: contar palavras (juntando com maps do episódio 5)

```go
package main

import (
	"fmt"
	"slices"
	"strings"
)

func main() {
	texto := "go é simples go é rápido go é compilado"

	contagem := map[string]int{}
	for _, palavra := range strings.Fields(texto) {
		contagem[palavra]++
	}

	palavras := make([]string, 0, len(contagem))
	for palavra := range contagem {
		palavras = append(palavras, palavra)
	}
	slices.Sort(palavras) // map não tem ordem; ordenamos as chaves

	for _, palavra := range palavras {
		fmt.Printf("%s: %d\n", palavra, contagem[palavra])
	}
}
```

Saída esperada:

```text
compilado: 1
go: 3
rápido: 1
simples: 1
é: 3
```

## Erros que não compilam (mostrar o erro na tela)

### Erro 1 — tentar alterar um byte da string

```go
package main

func main() {
	s := "golang"
	s[0] = 'G' // string é imutável
}
```

Erro do compilador: `cannot assign to s[0] (neither addressable nor a map index expression)`

### Erro 2 — somar string com int

```go
package main

import "fmt"

func main() {
	idade := 30
	fmt.Println("idade: " + idade) // use strconv.Itoa ou fmt.Sprintf
}
```

Erro do compilador: `invalid operation: "idade: " + idade (mismatched types untyped string and int)`

### Erro 3 — rune que não cabe num byte

```go
package main

import "fmt"

func main() {
	var simbolo byte = '€' // € é U+20AC: não cabe em 8 bits
	fmt.Println(simbolo)
}
```

Erro do compilador: `cannot use '€' (untyped rune constant 8364) as byte value in variable declaration (overflows)`
