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
