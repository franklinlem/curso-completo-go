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
