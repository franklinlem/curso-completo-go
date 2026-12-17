# Código — Episódio 5: Arrays, slices e maps

Fonte dedicada só com código para o NotebookLM (Módulo 2 — Dados, abertura).
Subir este arquivo como fonte junto com o roteiro do episódio 5.
Cada bloco abaixo é um slide de código: exibir integralmente, sem resumir.
Cada bloco é um programa completo: rode um de cada vez, no projeto ola-go do episódio 1 (troque o main.go ou crie uma pasta por exemplo).

## 1. Array — tamanho fixo faz parte do tipo

```go
package main

import "fmt"

func main() {
	var notas [3]float64 // [3]float64 é um tipo; [4]float64 seria outro
	notas[0] = 7.5
	notas[1] = 8.0
	notas[2] = 9.5

	fmt.Println("notas:", notas)
	fmt.Println("quantidade:", len(notas))
	fmt.Println("primeira:", notas[0])
}
```

Saída esperada:

```text
notas: [7.5 8 9.5]
quantidade: 3
primeira: 7.5
```

## 2. Array literal — o compilador conta com `...`

```go
package main

import "fmt"

func main() {
	linguagens := [...]string{"Go", "Rust", "Python"}

	for indice, linguagem := range linguagens {
		fmt.Printf("%d: %s\n", indice, linguagem)
	}
}
```

Saída esperada:

```text
0: Go
1: Rust
2: Python
```

## 3. Slice — a lista que cresce com `append`

```go
package main

import "fmt"

func main() {
	frutas := []string{"maçã", "banana"} // sem número entre [] = slice
	fmt.Println("antes:", frutas, "len:", len(frutas))

	frutas = append(frutas, "laranja") // append devolve o slice novo: sempre reatribua
	frutas = append(frutas, "uva", "pera")

	fmt.Println("depois:", frutas, "len:", len(frutas))
}
```

Saída esperada:

```text
antes: [maçã banana] len: 2
depois: [maçã banana laranja uva pera] len: 5
```

## 4. Fatiar um slice — `[início:fim]`, fim exclusivo, com `len` e `cap`

```go
package main

import "fmt"

func main() {
	numeros := []int{10, 20, 30, 40, 50}

	meio := numeros[1:4] // índices 1, 2 e 3 — o 4 fica de fora
	fmt.Println("meio:", meio)
	fmt.Println("len:", len(meio), "cap:", cap(meio)) // cap vai até o fim do array interno

	fmt.Println("do início até o 2:", numeros[:3])
	fmt.Println("do 3 até o fim:", numeros[3:])
}
```

Saída esperada:

```text
meio: [20 30 40]
len: 3 cap: 4
do início até o 2: [10 20 30]
do 3 até o fim: [40 50]
```

## 5. A armadilha — slice compartilha o array interno

```go
package main

import "fmt"

func main() {
	original := []int{1, 2, 3, 4}
	parte := original[1:3]

	parte[0] = 99 // mexe no mesmo array interno...

	fmt.Println("parte:", parte)
	fmt.Println("original:", original) // ...e o original muda junto!
}
```

Saída esperada:

```text
parte: [99 3]
original: [1 99 3 4]
```

## 6. Cópia de verdade — `make` + `copy`

```go
package main

import "fmt"

func main() {
	original := []int{1, 2, 3, 4}

	copia := make([]int, len(original)) // make(tipo, len) — cap opcional no 3º argumento
	copiados := copy(copia, original)

	copia[0] = 99

	fmt.Println("copiados:", copiados)
	fmt.Println("copia:", copia)
	fmt.Println("original intacto:", original)
}
```

Saída esperada:

```text
copiados: 4
copia: [99 2 3 4]
original intacto: [1 2 3 4]
```

## 7. Pacote `slices` — ordenar, buscar e remover sem escrever o loop

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	idades := []int{30, 25, 40, 25}

	slices.Sort(idades)
	fmt.Println("ordenadas:", idades)
	fmt.Println("tem 40?", slices.Contains(idades, 40))
	fmt.Println("maior:", slices.Max(idades))

	semDuplicadas := slices.Compact(idades) // remove vizinhos iguais (por isso ordenar antes)
	fmt.Println("sem duplicadas:", semDuplicadas)
}
```

Saída esperada:

```text
ordenadas: [25 25 30 40]
tem 40? true
maior: 40
sem duplicadas: [25 30 40]
```

## 8. Map — chave → valor, com o teste de existência (comma-ok)

```go
package main

import "fmt"

func main() {
	estoque := map[string]int{
		"teclado": 12,
		"mouse":   30,
	}

	estoque["monitor"] = 5 // inserir é só atribuir
	delete(estoque, "mouse")

	quantidade, existe := estoque["teclado"]
	fmt.Println("teclado:", quantidade, "existe:", existe)

	// sem o comma-ok, chave ausente devolve o zero value — e você não sabe se é 0 de verdade
	quantidade, existe = estoque["mouse"]
	fmt.Println("mouse:", quantidade, "existe:", existe)
}
```

Saída esperada:

```text
teclado: 12 existe: true
mouse: 0 existe: false
```

## 9. Map não tem ordem — ordene as chaves para imprimir

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	capitais := map[string]string{
		"SP": "São Paulo",
		"RJ": "Rio de Janeiro",
		"MG": "Belo Horizonte",
	}

	// range direto no map sai em ordem aleatória, de propósito
	for _, uf := range slices.Sorted(maps.Keys(capitais)) {
		fmt.Printf("%s: %s\n", uf, capitais[uf])
	}
}
```

Saída esperada:

```text
MG: Belo Horizonte
RJ: Rio de Janeiro
SP: São Paulo
```

## 10. Projeto do episódio — média de notas por aluno (map de slices)

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	notas := map[string][]float64{
		"Ana":   {8.0, 9.0, 7.0},
		"Bruno": {6.0, 7.5, 9.0},
		"Carla": {10.0, 9.5, 8.5},
	}

	for _, aluno := range slices.Sorted(maps.Keys(notas)) {
		soma := 0.0
		for _, nota := range notas[aluno] {
			soma += nota
		}
		media := soma / float64(len(notas[aluno]))
		fmt.Printf("%s: média %.2f\n", aluno, media)
	}
}
```

Saída esperada:

```text
Ana: média 8.00
Bruno: média 7.50
Carla: média 9.33
```

## Erros que NÃO compilam (mostrar a mensagem do compilador)

### Erro 1 — índice fora do array é pego na compilação

```go
package main

import "fmt"

func main() {
	notas := [3]float64{7.5, 8.0, 9.5}
	fmt.Println(notas[3]) // índices válidos: 0, 1 e 2
}
```

Mensagem do compilador:

```text
invalid argument: index 3 out of bounds [0:3]
```

### Erro 2 — valor do tipo errado no map

```go
package main

import "fmt"

func main() {
	estoque := map[string]int{"teclado": 12}
	estoque["mouse"] = "trinta" // o valor do map é int, não string
	fmt.Println(estoque)
}
```

Mensagem do compilador:

```text
cannot use "trinta" (untyped string constant) as int value in assignment
```

### Erro 3 — slice não se compara com `==` (só com `nil`)

```go
package main

import "fmt"

func main() {
	a := []int{1, 2, 3}
	b := []int{1, 2, 3}
	fmt.Println(a == b) // para comparar conteúdo: slices.Equal(a, b)
}
```

Mensagem do compilador:

```text
invalid operation: a == b (slice can only be compared to nil)
```
