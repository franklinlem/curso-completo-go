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
