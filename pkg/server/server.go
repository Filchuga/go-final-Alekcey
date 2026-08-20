package server

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Filchuga/go-final-Alekcey/pkg/api"
)

type Server struct {
	httpServer *http.Server
	port       string
}

func New(port string) *Server {
	mux := http.NewServeMux()
	api.InitApi(mux)

	return &Server{
		httpServer: &http.Server{
			Addr:    ":" + port,
			Handler: mux,
		},
		port: port,
	}
}

func (s *Server) Run() error {
	log.Printf("Запуск сервера на порту %s", s.port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("Ошибка при запуске сервера: %v", err)
		}
	}()

	<-sigChan
	log.Println("Получен сигнал остановки. Завершаем работу...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		log.Printf("Ошибка при остановке сервера: %v", err)
		return err
	}

	log.Println("Сервер остановлен.")
	return nil
}

func (s *Server) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return s.httpServer.Shutdown(ctx)
}
