# Código — Episódio 16: net/http, JSON e API REST

Fonte dedicada só com código para o NotebookLM (Módulo 5 — Na prática).
Subir este arquivo como fonte junto com o roteiro do episódio 16.
Cada bloco abaixo é um slide de código: exibir integralmente, sem resumir.
Cada bloco é um programa completo e independente (`package main`): salve como `main.go` e rode com `go run main.go`. Os blocos de servidor escutam em `http://localhost:8080` e ficam rodando até você apertar Ctrl+C; os comandos `curl` de cada saída rodam em outro terminal.
Todos os programas foram testados com Go 1.27.4, e as saídas abaixo são as saídas reais observadas.

## 1. O servidor mais simples: handler + `ListenAndServe`

```go
package main

import (
	"fmt"
	"log"
	"net/http"
)

// Um handler é só uma função: recebe a resposta e a requisição.
func ola(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Olá, mundo!")
}

func main() {
	http.HandleFunc("/", ola) // registra a rota "/"

	log.Println("servidor em http://localhost:8080")
	// ListenAndServe bloqueia: fica escutando até dar erro ou ser encerrado.
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

Saída de `curl http://localhost:8080/`:

```text
Olá, mundo!
```

Um handler é só uma função com a assinatura `(w http.ResponseWriter, r *http.Request)`. Escrever em `w` é escrever a resposta. Sem framework nenhum: é a biblioteca padrão.

## 2. `ServeMux` moderno: método + caminho + `PathValue` (Go 1.22+)

```go
package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// ServeMux novo (Go 1.22+): o padrão inclui método e variáveis de caminho.
	mux := http.NewServeMux()

	mux.HandleFunc("GET /usuarios/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id") // lê o {id} da URL
		fmt.Fprintf(w, "usuário %s\n", id)
	})

	mux.HandleFunc("POST /usuarios", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated) // 201
		fmt.Fprintln(w, "usuário criado")
	})

	log.Println("servidor em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

Saídas reais:

```text
$ curl http://localhost:8080/usuarios/42
usuário 42
$ curl -X POST http://localhost:8080/usuarios
usuário criado            (HTTP 201)
$ curl -i -X DELETE http://localhost:8080/usuarios/42
HTTP/1.1 405 Method Not Allowed
Allow: GET, HEAD
```

Desde o Go 1.22, o `ServeMux` da biblioteca padrão entende método e variáveis de caminho (`{id}`) no padrão da rota — muito do que antes exigia um roteador externo. Método errado na rota certa responde **405** sozinho, com o cabeçalho `Allow` listando os métodos aceitos.

## 3. JSON de saída: struct tags e `json.NewEncoder`

```go
package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// As tags `json:"..."` definem o nome de cada campo no JSON.
type Produto struct {
	ID    int     `json:"id"`
	Nome  string  `json:"nome"`
	Preco float64 `json:"preco"`
	// omitempty: some do JSON se estiver vazio/zero.
	Descricao string `json:"descricao,omitempty"`
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /produto", func(w http.ResponseWriter, r *http.Request) {
		produto := Produto{ID: 1, Nome: "Teclado mecânico", Preco: 349.90}

		w.Header().Set("Content-Type", "application/json")
		// Encode escreve o JSON direto na resposta (com \n no final).
		if err := json.NewEncoder(w).Encode(produto); err != nil {
			log.Println("erro ao codificar JSON:", err)
		}
	})

	log.Println("servidor em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

Saída de `curl -i http://localhost:8080/produto` (cabeçalhos `Date` e `Content-Length` omitidos):

```text
HTTP/1.1 200 OK
Content-Type: application/json

{"id":1,"nome":"Teclado mecânico","preco":349.9}
```

Repare: `349.90` vira `349.9` — JSON é número, não formata moeda. E o campo `Descricao`, vazio com `omitempty`, nem aparece.

## 4. JSON de entrada: decode + validação

```go
package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type NovoProduto struct {
	Nome  string  `json:"nome"`
	Preco float64 `json:"preco"`
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /produtos", func(w http.ResponseWriter, r *http.Request) {
		var entrada NovoProduto

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields() // rejeita campo que não existe na struct
		if err := decoder.Decode(&entrada); err != nil {
			http.Error(w, "JSON inválido: "+err.Error(), http.StatusBadRequest) // 400
			return
		}

		// Decodificar não é validar: confira as regras do seu domínio.
		if entrada.Nome == "" || entrada.Preco <= 0 {
			http.Error(w, "nome é obrigatório e preço deve ser maior que zero", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated) // 201
		json.NewEncoder(w).Encode(entrada)
	})

	log.Println("servidor em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

Saídas reais (quatro requisições):

```text
$ curl -X POST localhost:8080/produtos -d '{"nome":"Mouse","preco":99.9}'
{"nome":"Mouse","preco":99.9}            (HTTP 201)

$ curl -X POST localhost:8080/produtos -d '{"nome":"Mouse","preco":99.9,"cor":"preto"}'
JSON inválido: json: unknown field "cor" (HTTP 400)

$ curl -X POST localhost:8080/produtos -d '{"nome":"","preco":-1}'
nome é obrigatório e preço deve ser maior que zero (HTTP 400)

$ curl -X POST localhost:8080/produtos -d '{quebrado'
JSON inválido: invalid character 'q' looking for beginning of object key string (HTTP 400)
```

`DisallowUnknownFields` pega erro de digitação do cliente em vez de ignorar em silêncio. E decodificar não é validar: JSON bem formado com preço negativo continua sendo entrada inválida.

## 5. CRUD completo em memória, protegido com `sync.Mutex`

```go
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
)

type Tarefa struct {
	ID     int    `json:"id"`
	Titulo string `json:"titulo"`
	Feita  bool   `json:"feita"`
}

// Cada requisição roda numa goroutine: sem Mutex, o mapa vira corrida de dados.
type Banco struct {
	mu      sync.Mutex
	proximo int
	tarefas map[int]Tarefa
}

func (b *Banco) listar(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	defer b.mu.Unlock()

	lista := make([]Tarefa, 0, len(b.tarefas))
	for _, t := range b.tarefas {
		lista = append(lista, t)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lista)
}

func (b *Banco) criar(w http.ResponseWriter, r *http.Request) {
	var entrada Tarefa
	if err := json.NewDecoder(r.Body).Decode(&entrada); err != nil || entrada.Titulo == "" {
		http.Error(w, "informe um título válido", http.StatusBadRequest)
		return
	}

	b.mu.Lock()
	b.proximo++
	entrada.ID = b.proximo
	b.tarefas[entrada.ID] = entrada
	b.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // 201
	json.NewEncoder(w).Encode(entrada)
}

func (b *Banco) buscar(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))

	b.mu.Lock()
	tarefa, existe := b.tarefas[id]
	b.mu.Unlock()

	if !existe {
		http.Error(w, "tarefa não encontrada", http.StatusNotFound) // 404
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tarefa)
}

func (b *Banco) apagar(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))

	b.mu.Lock()
	_, existe := b.tarefas[id]
	delete(b.tarefas, id)
	b.mu.Unlock()

	if !existe {
		http.Error(w, "tarefa não encontrada", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent) // 204: deu certo, sem corpo
}

func main() {
	banco := &Banco{tarefas: make(map[int]Tarefa)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tarefas", banco.listar)
	mux.HandleFunc("POST /tarefas", banco.criar)
	mux.HandleFunc("GET /tarefas/{id}", banco.buscar)
	mux.HandleFunc("DELETE /tarefas/{id}", banco.apagar)

	log.Println("servidor em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

Saídas reais (na ordem: criar, listar, buscar, apagar, buscar de novo, listar):

```text
$ curl -X POST localhost:8080/tarefas -d '{"titulo":"Estudar Go"}'
{"id":1,"titulo":"Estudar Go","feita":false}   (HTTP 201)
$ curl localhost:8080/tarefas
[{"id":1,"titulo":"Estudar Go","feita":false}] (HTTP 200)
$ curl localhost:8080/tarefas/1
{"id":1,"titulo":"Estudar Go","feita":false}   (HTTP 200)
$ curl -X DELETE localhost:8080/tarefas/1
                                               (HTTP 204, sem corpo)
$ curl localhost:8080/tarefas/1
tarefa não encontrada                          (HTTP 404)
$ curl localhost:8080/tarefas
[]                                             (HTTP 200)
```

Cada requisição roda numa goroutine própria (lembra do episódio 13?): sem o `Mutex`, duas requisições simultâneas no mesmo mapa são corrida de dados — e o Go pode derrubar o programa com `fatal error: concurrent map writes`. Detalhe: a lista sai de um mapa, então com várias tarefas a **ordem não é garantida**; API de verdade ordena antes de responder. E repare no `[]` da lista vazia: inicializar a slice com `make` evita o `null` que quebraria o cliente.

## 6. Status codes e erro em JSON: um formato só

```go
package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// Erro também é JSON: o cliente lê sempre o mesmo formato.
func erroJSON(w http.ResponseWriter, status int, mensagem string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status) // o status vem ANTES de escrever o corpo
	json.NewEncoder(w).Encode(map[string]string{"erro": mensagem})
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /produtos/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") != "1" {
			erroJSON(w, http.StatusNotFound, "produto não encontrado") // 404
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"id": 1, "nome": "Teclado mecânico"})
	})

	mux.HandleFunc("POST /produtos", func(w http.ResponseWriter, r *http.Request) {
		var entrada struct {
			Nome string `json:"nome"`
		}
		if err := json.NewDecoder(r.Body).Decode(&entrada); err != nil {
			erroJSON(w, http.StatusBadRequest, "JSON inválido") // 400
			return
		}
		if entrada.Nome == "" {
			erroJSON(w, http.StatusUnprocessableEntity, "nome é obrigatório") // 422
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated) // 201
		json.NewEncoder(w).Encode(entrada)
	})

	log.Println("servidor em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

Saídas reais:

```text
$ curl localhost:8080/produtos/1
{"id":1,"nome":"Teclado mecânico"}     (HTTP 200)
$ curl localhost:8080/produtos/99
{"erro":"produto não encontrado"}      (HTTP 404)
$ curl -X POST localhost:8080/produtos -d '{quebrado'
{"erro":"JSON inválido"}               (HTTP 400)
$ curl -X POST localhost:8080/produtos -d '{"nome":""}'
{"erro":"nome é obrigatório"}          (HTTP 422)
$ curl -X POST localhost:8080/produtos -d '{"nome":"Mouse"}'
{"nome":"Mouse"}                       (HTTP 201)
```

O mapa mental: **200** deu certo, **201** criou, **204** deu certo sem corpo, **400** requisição malformada, **404** não existe, **422** bem formada mas inválida, **500** erro nosso. Erro no mesmo formato do sucesso (`{"erro": ...}`) deixa o cliente simples.

## 7. Middleware de logging

```go
package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

// Para logar o status, embrulhamos o ResponseWriter e guardamos o código.
type gravador struct {
	http.ResponseWriter
	status int
}

func (g *gravador) WriteHeader(status int) {
	g.status = status
	g.ResponseWriter.WriteHeader(status)
}

// Middleware: recebe um handler e devolve outro handler.
func registrar(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		g := &gravador{ResponseWriter: w, status: http.StatusOK}
		proximo.ServeHTTP(g, r) // chama o handler de verdade
		log.Printf("%s %s -> %d em %s", r.Method, r.URL.Path, g.status, time.Since(inicio))
	})
}

func main() {
	mux := http.NewServeMux()
	// {$} = só a raiz exata; qualquer outra rota cai no 404.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Olá, mundo!")
	})

	log.Println("servidor em http://localhost:8080")
	// O middleware envolve o mux inteiro: vale para todas as rotas.
	log.Fatal(http.ListenAndServe(":8080", registrar(mux)))
}
```

Log real do servidor após `curl localhost:8080/` e `curl localhost:8080/nao-existe` (data/hora e duração variam a cada execução):

```text
2026/12/16 15:56:29 servidor em http://localhost:8080
2026/12/16 15:56:29 GET / -> 200 em 11.808µs
2026/12/16 15:56:29 GET /nao-existe -> 404 em 25.388µs
```

Middleware é função que recebe handler e devolve handler — o mesmo padrão que o Chi usa no próximo episódio. Como o `ResponseWriter` não expõe o status enviado, embrulhamos ele num struct que guarda o código no `WriteHeader`.

## 8. `http.Server` com timeouts: o que o atalho não faz

```go
package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Olá, mundo!")
	})

	// http.ListenAndServe usa timeouts infinitos: um cliente lento
	// segura a conexão para sempre. Com http.Server, você define limites.
	servidor := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,  // tempo para ler os cabeçalhos
		ReadTimeout:       10 * time.Second, // tempo para ler a requisição inteira
		WriteTimeout:      10 * time.Second, // tempo para escrever a resposta
		IdleTimeout:       60 * time.Second, // conexão ociosa esperando reuso
	}

	log.Println("servidor em http://localhost:8080")
	log.Fatal(servidor.ListenAndServe())
}
```

Saída de `curl http://localhost:8080/`:

```text
Olá, mundo!
```

`http.ListenAndServe` é atalho para desenvolvimento: sem timeouts, um cliente que envia a requisição a conta-gotas (ataque *slowloris*) segura a conexão indefinidamente. Em produção, monte o `http.Server` e defina os limites.

## 9. Testando handler com `httptest`, sem subir servidor

```go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
)

// O handler que queremos testar — sem subir servidor nenhum.
func produto(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"id": 1, "nome": "Teclado mecânico"})
}

func main() {
	// Num _test.go, este main viraria func TestProduto(t *testing.T).
	requisicao := httptest.NewRequest(http.MethodGet, "/produto", nil)
	gravador := httptest.NewRecorder() // captura a resposta em memória

	produto(gravador, requisicao) // chama o handler direto

	resposta := gravador.Result()
	fmt.Println("status:", resposta.StatusCode)
	fmt.Println("content-type:", resposta.Header.Get("Content-Type"))
	fmt.Print("corpo: ", gravador.Body.String())
}
```

Saída de `go run main.go`:

```text
status: 200
content-type: application/json
corpo: {"id":1,"nome":"Teclado mecânico"}
```

Num arquivo `_test.go` (episódio 15), o `main` vira `func TestProduto(t *testing.T)` e os `fmt.Println` viram conferências com `t.Errorf`. O handler é chamado direto, em memória: teste rápido, sem porta, sem rede.

## 10. Cliente HTTP: GET e POST com timeout

```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"time"
)

func main() {
	// Servidor de mentira só para o exemplo rodar sozinho.
	// Na prática, troque servidor.URL pela URL real da API.
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			var entrada map[string]any
			json.NewDecoder(r.Body).Decode(&entrada)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(entrada)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"id": 1, "nome": "Teclado mecânico"})
	}))
	defer servidor.Close()

	// Cliente com timeout: o padrão espera para sempre.
	cliente := &http.Client{Timeout: 5 * time.Second}

	// GET
	resposta, err := cliente.Get(servidor.URL + "/produto")
	if err != nil {
		log.Fatal(err)
	}
	corpo, _ := io.ReadAll(resposta.Body)
	resposta.Body.Close() // sempre feche o corpo
	fmt.Printf("GET -> %d %s", resposta.StatusCode, corpo)

	// POST com JSON
	enviado, _ := json.Marshal(map[string]string{"nome": "Mouse sem fio"})
	resposta, err = cliente.Post(servidor.URL+"/produtos", "application/json", bytes.NewReader(enviado))
	if err != nil {
		log.Fatal(err)
	}
	corpo, _ = io.ReadAll(resposta.Body)
	resposta.Body.Close()
	fmt.Printf("POST -> %d %s", resposta.StatusCode, corpo)
}
```

Saída de `go run main.go`:

```text
GET -> 200 {"id":1,"nome":"Teclado mecânico"}
POST -> 201 {"nome":"Mouse sem fio"}
```

O `httptest.NewServer` sobe um servidor de verdade numa porta livre, só para o exemplo rodar sozinho — troque `servidor.URL` pela URL da API real e o resto não muda. Dois hábitos que salvam: cliente com `Timeout` (o padrão espera para sempre) e fechar o `resposta.Body` sempre.

---

## Erros comuns (mostrar na tela)

### Erro 1 — Campo minúsculo some do JSON, sem erro nenhum

```go
package main

import (
	"encoding/json"
	"fmt"
)

type Produto struct {
	Nome  string  `json:"nome"`
	preco float64 `json:"preco"` // ERRADO: campo minúsculo é privado
}

func main() {
	dados, _ := json.Marshal(Produto{Nome: "Teclado", preco: 349.90})
	fmt.Println(string(dados)) // o preço some sem nenhum erro!
}
```

Saída real:

```text
{"nome":"Teclado"}
```

O pacote `encoding/json` só enxerga campo **exportado** (maiúsculo). O preço some em silêncio — nenhum erro, nenhum aviso em tempo de execução. Quem avisa é o `go vet`: `struct field preco has json tag but is not exported`. Rode `go vet ./...` sempre.

### Erro 2 — `WriteHeader` depois de escrever o corpo

```go
package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// ERRADO: Encode já envia o status 200 junto com o corpo.
		json.NewEncoder(w).Encode(map[string]string{"erro": "não encontrado"})
		w.WriteHeader(http.StatusNotFound) // tarde demais: é ignorado
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

Saída real de `curl -i http://localhost:8080/`:

```text
HTTP/1.1 200 OK
Content-Type: text/plain; charset=utf-8

{"erro":"não encontrado"}
```

E no log do servidor:

```text
http: superfluous response.WriteHeader call from main.main.func1 (main.go:13)
```

A primeira escrita no corpo já envia o status 200; o `WriteHeader(404)` depois é ignorado. Ordem certa: cabeçalhos, `WriteHeader`, corpo — como no bloco 6. Bônus do mesmo erro: sem definir `Content-Type` antes, o Go fareja o conteúdo e manda `text/plain`, não `application/json`.

### Erro 3 — `defer resposta.Body.Close()` antes de conferir o erro

```go
package main

import (
	"fmt"
	"net/http"
)

func main() {
	// ERRADO: o defer roda antes de conferir o erro.
	resposta, err := http.Get("http://localhost:59999/produto") // ninguém escutando
	defer resposta.Body.Close()                                 // resposta é nil se deu erro!
	if err != nil {
		fmt.Println("erro:", err)
		return
	}
	fmt.Println(resposta.Status)
}
```

Saída real (o programa quebra com panic, código de saída 2):

```text
panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x1 addr=0x40 pc=0x63317c]

goroutine 1 [running]:
main.main()
	main.go:11
```

Quando a requisição falha, `resposta` é `nil` — e o `defer` tenta fechar o corpo de um nil. Ordem certa: confira `err` primeiro, só então `defer resposta.Body.Close()` (como no bloco 10). O `go vet` também pega este: `using resposta before checking for errors`.
