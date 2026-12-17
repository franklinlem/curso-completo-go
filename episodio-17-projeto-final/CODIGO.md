# Código — Episódio 17: Projeto final — API REST completa com Chi

Fonte dedicada só com código para o NotebookLM (Módulo 5 — Na prática, episódio final da série).
Subir este arquivo como fonte junto com o roteiro do episódio 17.
Cada bloco abaixo é um slide de código: exibir integralmente, sem resumir.
Diferente dos episódios anteriores, aqui os blocos são os arquivos de **um projeto só**, na ordem em que são criados. No fim, o projeto inteiro roda, é testado e vira imagem Docker.
Todos os programas foram testados com Go 1.27.4 e Chi v5.5.0, e as saídas abaixo são as saídas reais observadas. (O `docker build` em si não foi executado neste ambiente, que não tem Docker; o binário que ele compila foi compilado e testado diretamente.)

O projeto: uma API REST de tarefas com CRUD completo, JSON, validação, middlewares do Chi (log, recuperação de panic, timeout, request ID), um middleware nosso de chave de API, testes com `httptest`, encerramento gracioso e Dockerfile. É o episódio 16 organizado como projeto de verdade.

## 1. Criando o projeto: módulo + dependência do Chi

```bash
mkdir tarefas-api && cd tarefas-api
go mod init github.com/franklinlem/tarefas-api
go get github.com/go-chi/chi/v5
```

Estrutura de pastas (o padrão `cmd/` + `internal/` do episódio 11):

```text
tarefas-api/
├── cmd/
│   └── api/
│       └── main.go              <- só sobe o servidor
├── internal/
│   └── tarefas/
│       ├── tarefa.go            <- domínio: modelo + banco em memória
│       ├── handler.go           <- handlers HTTP do CRUD
│       ├── rotas.go             <- roteador Chi + middlewares
│       └── handler_test.go      <- testes da API inteira
├── Dockerfile
├── go.mod
└── go.sum
```

O `go.mod` depois do `go get` e do `go mod tidy`:

```text
module github.com/franklinlem/tarefas-api

go 1.27.4

require github.com/go-chi/chi/v5 v5.5.0
```

O Chi é um roteador leve e 100% compatível com `net/http`: handler continua sendo `func(w http.ResponseWriter, r *http.Request)`, middleware continua sendo função que recebe handler e devolve handler (episódio 16). Nada do que você aprendeu é jogado fora — o Chi só organiza rotas e traz middlewares prontos.

## 2. O domínio: `internal/tarefas/tarefa.go`

```go
// Pacote tarefas concentra o domínio e os handlers HTTP da API.
package tarefas

import (
	"errors"
	"sort"
	"strings"
	"sync"
)

// Tarefa é o recurso da API. As tags definem os nomes no JSON.
type Tarefa struct {
	ID     int    `json:"id"`
	Titulo string `json:"titulo"`
	Feita  bool   `json:"feita"`
}

// Erros do domínio: o handler traduz cada um para um status HTTP.
var (
	ErrNaoEncontrada  = errors.New("tarefa não encontrada")
	ErrTituloInvalido = errors.New("título é obrigatório")
)

// Banco guarda as tarefas em memória. Cada requisição roda numa
// goroutine, então todo acesso ao mapa passa pelo Mutex.
type Banco struct {
	mu      sync.Mutex
	proximo int
	itens   map[int]Tarefa
}

func NovoBanco() *Banco {
	return &Banco{itens: make(map[int]Tarefa)}
}

func (b *Banco) Criar(titulo string) (Tarefa, error) {
	titulo = strings.TrimSpace(titulo)
	if titulo == "" {
		return Tarefa{}, ErrTituloInvalido
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.proximo++
	t := Tarefa{ID: b.proximo, Titulo: titulo}
	b.itens[t.ID] = t
	return t, nil
}

func (b *Banco) Listar() []Tarefa {
	b.mu.Lock()
	defer b.mu.Unlock()
	lista := make([]Tarefa, 0, len(b.itens))
	for _, t := range b.itens {
		lista = append(lista, t)
	}
	// Mapa não tem ordem: ordena pelo ID antes de responder.
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID < lista[j].ID })
	return lista
}

func (b *Banco) Buscar(id int) (Tarefa, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	t, existe := b.itens[id]
	if !existe {
		return Tarefa{}, ErrNaoEncontrada
	}
	return t, nil
}

func (b *Banco) Atualizar(id int, titulo string, feita bool) (Tarefa, error) {
	titulo = strings.TrimSpace(titulo)
	if titulo == "" {
		return Tarefa{}, ErrTituloInvalido
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, existe := b.itens[id]; !existe {
		return Tarefa{}, ErrNaoEncontrada
	}
	t := Tarefa{ID: id, Titulo: titulo, Feita: feita}
	b.itens[id] = t
	return t, nil
}

func (b *Banco) Apagar(id int) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, existe := b.itens[id]; !existe {
		return ErrNaoEncontrada
	}
	delete(b.itens, id)
	return nil
}
```

Repare na separação: este arquivo não sabe que HTTP existe. Ele conhece tarefas, regras (título obrigatório) e erros do domínio (`ErrNaoEncontrada`, `ErrTituloInvalido`). Quem traduz erro para status HTTP é o handler, no próximo bloco. O `Mutex` continua aqui, pelo mesmo motivo do episódio 16: cada requisição roda numa goroutine. E a lista sai ordenada pelo ID — mapa não tem ordem, API de verdade ordena antes de responder.

## 3. Os handlers: `internal/tarefas/handler.go`

```go
package tarefas

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// Servidor junta o banco e os handlers: é o que o main monta.
type Servidor struct {
	Banco *Banco
}

// responderJSON escreve qualquer valor como JSON com o status dado.
// A ordem importa: cabeçalho, status, corpo.
func responderJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(valor)
}

// responderErro mantém um formato só para todos os erros da API.
func responderErro(w http.ResponseWriter, status int, mensagem string) {
	responderJSON(w, status, map[string]string{"erro": mensagem})
}

// idDaURL lê o {id} da rota do Chi e converte para int.
func idDaURL(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		responderErro(w, http.StatusBadRequest, "id inválido")
		return 0, false
	}
	return id, true
}

// entrada é o corpo esperado no POST e no PUT.
type entrada struct {
	Titulo string `json:"titulo"`
	Feita  bool   `json:"feita"`
}

func decodificar(w http.ResponseWriter, r *http.Request) (entrada, bool) {
	var e entrada
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields() // campo digitado errado vira erro
	if err := decoder.Decode(&e); err != nil {
		responderErro(w, http.StatusBadRequest, "JSON inválido")
		return entrada{}, false
	}
	return e, true
}

// traduzirErro converte erro do domínio em status HTTP.
func traduzirErro(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNaoEncontrada):
		responderErro(w, http.StatusNotFound, err.Error()) // 404
	case errors.Is(err, ErrTituloInvalido):
		responderErro(w, http.StatusUnprocessableEntity, err.Error()) // 422
	default:
		responderErro(w, http.StatusInternalServerError, "erro interno") // 500
	}
}

func (s *Servidor) Listar(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, s.Banco.Listar())
}

func (s *Servidor) Criar(w http.ResponseWriter, r *http.Request) {
	e, ok := decodificar(w, r)
	if !ok {
		return
	}
	t, err := s.Banco.Criar(e.Titulo)
	if err != nil {
		traduzirErro(w, err)
		return
	}
	responderJSON(w, http.StatusCreated, t) // 201
}

func (s *Servidor) Buscar(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaURL(w, r)
	if !ok {
		return
	}
	t, err := s.Banco.Buscar(id)
	if err != nil {
		traduzirErro(w, err)
		return
	}
	responderJSON(w, http.StatusOK, t)
}

func (s *Servidor) Atualizar(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaURL(w, r)
	if !ok {
		return
	}
	e, ok := decodificar(w, r)
	if !ok {
		return
	}
	t, err := s.Banco.Atualizar(id, e.Titulo, e.Feita)
	if err != nil {
		traduzirErro(w, err)
		return
	}
	responderJSON(w, http.StatusOK, t)
}

func (s *Servidor) Apagar(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaURL(w, r)
	if !ok {
		return
	}
	if err := s.Banco.Apagar(id); err != nil {
		traduzirErro(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent) // 204: deu certo, sem corpo
}
```

Três ajudantes fazem o trabalho repetido: `responderJSON` (cabeçalho, status, corpo — nessa ordem), `responderErro` (um formato só: `{"erro": "..."}`) e `traduzirErro` (erro do domínio vira 404, 422 ou 500 com `errors.Is`, do episódio 10). O `chi.URLParam(r, "id")` lê o `{id}` da rota — é o equivalente ao `r.PathValue` do episódio 16 (no Chi v5.5.0 os dois funcionam; testamos). `DisallowUnknownFields` continua pegando campo digitado errado.

## 4. Rotas e middlewares: `internal/tarefas/rotas.go`

```go
package tarefas

import (
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Rotas monta o roteador do Chi com middlewares e o CRUD completo.
// O Chi é 100% compatível com net/http: handler continua sendo
// func(w http.ResponseWriter, r *http.Request).
func (s *Servidor) Rotas() http.Handler {
	r := chi.NewRouter()

	// Middlewares prontos do Chi, na ordem em que envolvem a requisição.
	r.Use(middleware.RequestID)                 // id único por requisição
	r.Use(middleware.RealIP)                    // IP real atrás de proxy
	r.Use(middleware.Logger)                    // log de método, rota, status e tempo
	r.Use(middleware.Recoverer)                 // panic vira 500, não derruba o servidor
	r.Use(middleware.Timeout(30 * time.Second)) // cancela requisição demorada

	r.Get("/saude", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Route agrupa as rotas de /tarefas num bloco só.
	// With aplica o middleware de chave só neste grupo.
	r.With(ChaveAPI).Route("/tarefas", func(r chi.Router) {
		r.Get("/", s.Listar) // GET    /tarefas
		r.Post("/", s.Criar) // POST   /tarefas
		r.Get("/{id}", s.Buscar)
		r.Put("/{id}", s.Atualizar)
		r.Delete("/{id}", s.Apagar)
	})

	// Rota que não existe também responde no formato da API.
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		responderErro(w, http.StatusNotFound, "rota não encontrada")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		responderErro(w, http.StatusMethodNotAllowed, "método não permitido")
	})

	return r
}

// ChaveAPI é um middleware nosso: exige o cabeçalho X-API-Key.
// Sem a variável de ambiente API_KEY definida, ele deixa passar
// (modo desenvolvimento). Em produção, defina a chave.
func ChaveAPI(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		esperada := os.Getenv("API_KEY")
		if esperada != "" && r.Header.Get("X-API-Key") != esperada {
			responderErro(w, http.StatusUnauthorized, "chave de API inválida") // 401
			return
		}
		proximo.ServeHTTP(w, r)
	})
}
```

Aqui está o coração do episódio. `r.Use` empilha middlewares prontos do Chi: `RequestID` dá um id a cada requisição (aparece no log), `Logger` registra método, rota, status e tempo, `Recoverer` transforma panic em erro 500 sem derrubar o servidor, `Timeout` cancela requisição que demora demais. `r.Route("/tarefas", ...)` agrupa o CRUD num bloco só, e `r.With(ChaveAPI)` aplica o **nosso** middleware só nesse grupo — a rota `/saude` fica aberta para o monitoramento, as tarefas exigem o cabeçalho `X-API-Key` quando a variável `API_KEY` está definida. `NotFound` e `MethodNotAllowed` fazem até o erro de rota responder no formato JSON da API.

## 5. O servidor: `cmd/api/main.go`

```go
// Comando api: sobe o servidor HTTP da API de tarefas.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/franklinlem/tarefas-api/internal/tarefas"
)

func main() {
	// Porta vem do ambiente (12-factor): quem hospeda escolhe.
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}

	servidor := &tarefas.Servidor{Banco: tarefas.NovoBanco()}

	httpServer := &http.Server{
		Addr:              ":" + porta,
		Handler:           servidor.Rotas(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Graceful shutdown: Ctrl+C ou SIGTERM não corta requisição no meio.
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	go func() {
		log.Println("API em http://localhost:" + porta)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done() // espera o sinal de encerramento
	log.Println("encerrando, aguardando requisições em andamento...")

	ctxDesligar, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	if err := httpServer.Shutdown(ctxDesligar); err != nil {
		log.Fatal("erro ao encerrar:", err)
	}
	log.Println("servidor encerrado")
}
```

O `main` ficou pequeno de propósito: lê a porta do ambiente (quem hospeda escolhe — é assim que Coolify, Fly, Render e afins funcionam), monta o `http.Server` com os timeouts do episódio 16 e trata o encerramento gracioso: Ctrl+C ou `SIGTERM` (o sinal que o Docker manda ao parar o container) espera as requisições em andamento terminarem antes de sair, em vez de cortar tudo no meio. `signal.NotifyContext` amarra o sinal a um `context` — o episódio 14 fechando o curso.

## 6. Rodando e testando na mão

```bash
go run ./cmd/api
# API em http://localhost:8080
```

Sequência real de `curl` contra o servidor (respostas observadas):

```text
$ curl localhost:8080/saude
{"status":"ok"}                                            (HTTP 200)

$ curl -X POST localhost:8080/tarefas -d '{"titulo":"Estudar Go"}'
{"id":1,"titulo":"Estudar Go","feita":false}               (HTTP 201)

$ curl -X POST localhost:8080/tarefas -d '{"titulo":"Gravar o episódio 17"}'
{"id":2,"titulo":"Gravar o episódio 17","feita":false}     (HTTP 201)

$ curl localhost:8080/tarefas
[{"id":1,"titulo":"Estudar Go","feita":false},{"id":2,"titulo":"Gravar o episódio 17","feita":false}]

$ curl -X PUT localhost:8080/tarefas/1 -d '{"titulo":"Estudar Go","feita":true}'
{"id":1,"titulo":"Estudar Go","feita":true}                (HTTP 200)

$ curl -X DELETE localhost:8080/tarefas/2
                                                             (HTTP 204, sem corpo)
$ curl localhost:8080/tarefas/2
{"erro":"tarefa não encontrada"}                           (HTTP 404)

$ curl -X POST localhost:8080/tarefas -d '{"titulo":""}'
{"erro":"título é obrigatório"}                            (HTTP 422)

$ curl localhost:8080/tarefas
[{"id":1,"titulo":"Estudar Go","feita":true}]
```

E o log do servidor, gerado pelo middleware `Logger` (data, id e duração variam a cada execução):

```text
2026/12/17 11:24:48 [htch-runtime/...-000003] "POST http://127.0.0.1:8080/tarefas HTTP/1.1" from 127.0.0.1:56210 - 201 45B in 207.751µs
2026/12/17 11:24:48 [htch-runtime/...-000006] "PUT http://127.0.0.1:8080/tarefas/1 HTTP/1.1" from 127.0.0.1:56234 - 200 44B in 133.63µs
2026/12/17 11:24:48 [htch-runtime/...-000007] "DELETE http://127.0.0.1:8080/tarefas/2 HTTP/1.1" from 127.0.0.1:56248 - 204 0B in 40.11µs
```

Com a chave definida, o grupo `/tarefas` fecha:

```bash
API_KEY=segredo go run ./cmd/api
curl localhost:8080/tarefas                            # {"erro":"chave de API inválida"} (401)
curl -H "X-API-Key: segredo" localhost:8080/tarefas    # [] (200)
curl localhost:8080/saude                              # {"status":"ok"} (200, aberta)
```

## 7. Testes da API inteira: `internal/tarefas/handler_test.go`

```go
package tarefas

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// novoServidorTeste monta a API inteira em memória, sem abrir porta.
func novoServidorTeste() http.Handler {
	s := &Servidor{Banco: NovoBanco()}
	return s.Rotas()
}

func requisitar(t *testing.T, handler http.Handler, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
	gravador := httptest.NewRecorder()
	handler.ServeHTTP(gravador, req)
	return gravador
}

func TestCRUDCompleto(t *testing.T) {
	api := novoServidorTeste()

	// Criar
	resp := requisitar(t, api, http.MethodPost, "/tarefas", `{"titulo":"Estudar Go"}`)
	if resp.Code != http.StatusCreated {
		t.Fatalf("criar: status %d, corpo %s", resp.Code, resp.Body)
	}
	if !strings.Contains(resp.Body.String(), `"id":1`) {
		t.Errorf("criar: corpo inesperado %s", resp.Body)
	}

	// Listar
	resp = requisitar(t, api, http.MethodGet, "/tarefas", "")
	if resp.Code != http.StatusOK || !strings.Contains(resp.Body.String(), "Estudar Go") {
		t.Errorf("listar: status %d, corpo %s", resp.Code, resp.Body)
	}

	// Atualizar marcando como feita
	resp = requisitar(t, api, http.MethodPut, "/tarefas/1", `{"titulo":"Estudar Go","feita":true}`)
	if resp.Code != http.StatusOK || !strings.Contains(resp.Body.String(), `"feita":true`) {
		t.Errorf("atualizar: status %d, corpo %s", resp.Code, resp.Body)
	}

	// Apagar e confirmar que sumiu
	resp = requisitar(t, api, http.MethodDelete, "/tarefas/1", "")
	if resp.Code != http.StatusNoContent {
		t.Errorf("apagar: status %d", resp.Code)
	}
	resp = requisitar(t, api, http.MethodGet, "/tarefas/1", "")
	if resp.Code != http.StatusNotFound {
		t.Errorf("buscar apagada: status %d, queria 404", resp.Code)
	}
}

func TestErros(t *testing.T) {
	api := novoServidorTeste()
	casos := []struct {
		nome, metodo, caminho, corpo string
		status                       int
	}{
		{"título vazio", http.MethodPost, "/tarefas", `{"titulo":""}`, http.StatusUnprocessableEntity},
		{"JSON quebrado", http.MethodPost, "/tarefas", `{quebrado`, http.StatusBadRequest},
		{"campo desconhecido", http.MethodPost, "/tarefas", `{"titulo":"x","cor":"azul"}`, http.StatusBadRequest},
		{"id não numérico", http.MethodGet, "/tarefas/abc", "", http.StatusBadRequest},
		{"não existe", http.MethodGet, "/tarefas/99", "", http.StatusNotFound},
		{"rota não existe", http.MethodGet, "/nada", "", http.StatusNotFound},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			resp := requisitar(t, api, c.metodo, c.caminho, c.corpo)
			if resp.Code != c.status {
				t.Errorf("status %d, queria %d (corpo %s)", resp.Code, c.status, resp.Body)
			}
		})
	}
}

func TestChaveAPI(t *testing.T) {
	t.Setenv("API_KEY", "segredo-de-teste")
	api := novoServidorTeste()

	resp := requisitar(t, api, http.MethodGet, "/tarefas", "")
	if resp.Code != http.StatusUnauthorized {
		t.Errorf("sem chave: status %d, queria 401", resp.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/tarefas", nil)
	req.Header.Set("X-API-Key", "segredo-de-teste")
	gravador := httptest.NewRecorder()
	api.ServeHTTP(gravador, req)
	if gravador.Code != http.StatusOK {
		t.Errorf("com chave: status %d, queria 200", gravador.Code)
	}
}
```

Saída real de `go test ./...` (sem o log de cada requisição, que o middleware imprime também nos testes):

```text
=== RUN   TestCRUDCompleto
--- PASS: TestCRUDCompleto (0.00s)
=== RUN   TestErros
=== RUN   TestErros/título_vazio
=== RUN   TestErros/JSON_quebrado
=== RUN   TestErros/campo_desconhecido
=== RUN   TestErros/id_não_numérico
=== RUN   TestErros/não_existe
=== RUN   TestErros/rota_não_existe
--- PASS: TestErros (0.00s)
=== RUN   TestChaveAPI
--- PASS: TestChaveAPI (0.00s)
PASS
ok      github.com/franklinlem/tarefas-api/internal/tarefas     0.009s
```

O truque é o `novoServidorTeste`: monta o roteador inteiro em memória e chama `ServeHTTP` direto, sem abrir porta — o `httptest` dos episódios 15 e 16 testando a API completa, incluindo middleware de chave com `t.Setenv`. Teste rápido assim roda a cada salvamento e no CI sem esforço.

## 8. Deploy: Dockerfile em dois estágios

```dockerfile
# Build em dois estágios: compila com o Go completo e
# entrega só o binário numa imagem mínima.
FROM golang:1.27-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# CGO desligado = binário estático, roda em qualquer Linux.
RUN CGO_ENABLED=0 go build -o /api ./cmd/api

FROM alpine:3.22
RUN adduser -D app
USER app
COPY --from=build /api /api
EXPOSE 8080
CMD ["/api"]
```

```bash
docker build -t tarefas-api .
docker run -p 8080:8080 -e API_KEY=segredo tarefas-api
curl localhost:8080/saude
```

O primeiro estágio compila com a imagem completa do Go; o segundo entrega só o binário estático (`CGO_ENABLED=0`) numa imagem Alpine mínima, rodando como usuário sem privilégios. É esse container que sobe em qualquer lugar: um VPS com Coolify, Fly.io, Railway, Render. A porta e a chave vêm por variável de ambiente — o mesmo binário roda em desenvolvimento e produção sem recompilar.

---

## Erros comuns (mostrar na tela)

### Erro 1 — Importar o Chi sem adicionar a dependência

```go
import "github.com/go-chi/chi/v5" // sem go get antes
```

Saída real de `go build ./...`:

```text
main.go:7:2: no required module provides package github.com/go-chi/chi/v5; to add it:
        go get github.com/go-chi/chi/v5
```

Importar não instala. Dependência externa entra com `go get` (que atualiza `go.mod` e `go.sum`) e sai com `go mod tidy` quando não é mais usada. O `go.sum` é a trava de integridade: garante que o código baixado é exatamente o esperado.

### Erro 2 — `r.Use` depois das rotas

```go
r := chi.NewRouter()
r.Get("/", handler)
r.Use(middleware.Logger) // ERRADO: middleware depois da rota
```

Saída real (o programa quebra na subida, código de saída 2):

```text
panic: chi: all middlewares must be defined before routes on a mux
```

Middleware no Chi vale para as rotas registradas depois dele, então a ordem é: primeiro todos os `r.Use`, depois as rotas. O panic é proposital — melhor quebrar na subida do que rodar sem o middleware que você achou que tinha ligado. Para middleware só num grupo, use `r.With(...)` como no bloco 4.

### Erro 3 — Achar que dado em memória é banco de dados

```text
$ curl -X POST localhost:8080/tarefas -d '{"titulo":"Estudar Go"}'
{"id":1,"titulo":"Estudar Go","feita":false}
# reinicia o servidor (Ctrl+C e go run de novo)
$ curl localhost:8080/tarefas
[]
```

O mapa vive na memória do processo: reiniciou, zerou. Para o projeto final está ótimo — o foco é a API —, mas produção de verdade troca o `Banco` por PostgreSQL ou SQLite. E aqui está a beleza da separação do bloco 2: os handlers chamam métodos do `Banco`, então trocar a implementação por SQL não muda handler, rota nem teste de API. É para isso que serve separar domínio de HTTP.

---

## Encerramento da série

Você começou no episódio 1 com um `Hello World` e termina com uma API REST completa: rotas agrupadas, middlewares, validação, erros em JSON, testes automatizados, encerramento gracioso e imagem Docker pronta para deploy. No caminho: tipos e zero values, slices e maps, structs e ponteiros, interfaces, erros como valores, pacotes e módulos, generics, goroutines, channels, context, testes, benchmarks, fuzzing e a biblioteca `net/http` inteira.

Próximos passos naturais a partir deste projeto: trocar o banco em memória por PostgreSQL (`database/sql` + `pgx`), autenticação com JWT no lugar da chave fixa, paginação na listagem, `slog` para log estruturado e um CI rodando `go vet` e `go test` a cada push.

**Exercício final:** adicione um campo `prioridade` (1 a 3) à tarefa — modelo, validação no domínio, JSON, filtro `GET /tarefas?prioridade=1` e um teste novo. Se você conseguir fazer isso sem olhar os episódios anteriores, o curso cumpriu o papel. Obrigado por acompanhar até aqui!
