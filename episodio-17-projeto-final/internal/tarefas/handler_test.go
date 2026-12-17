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
