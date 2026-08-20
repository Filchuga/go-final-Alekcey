package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Filchuga/go-final-Alekcey/pkg/db"
	"github.com/Filchuga/go-final-Alekcey/pkg/server"
	_ "github.com/mattn/go-sqlite3"
)

func closeDB() {
	if db.DB == nil {
		return
	}
	if err := db.DB.Close(); err != nil {
		log.Printf("Предупреждение: ошибка при закрытии БД: %v", err)
		return
	}
	log.Println("Соединение с БД успешно закрыто.")
}

func main() {
	if err := db.InitDB("scheduler.db"); err != nil {
		log.Fatalf("Критическая ошибка: не удалось инициализировать БД: %v", err)
	}
	log.Println("База данных успешно инициализирована.")

	defer closeDB()

	appServer := server.New("7540")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := appServer.Run(); err != nil {
			log.Printf("Сервер завершил работу: %v", err)
		}
	}()

	<-quit
	log.Println("Получен сигнал остановки. Завершаем работу...")

	if err := appServer.Stop(); err != nil {
		log.Printf("Ошибка при плановой остановке сервера: %v", err)
	}

	log.Println("Остановка приложения завершена.")
}
