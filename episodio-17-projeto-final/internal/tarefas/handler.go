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
