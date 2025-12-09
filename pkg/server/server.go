// pkg/server/server.go
package server

import (
	"context"
	"go_final_project/pkg/api"
	"go_final_project/pkg/db"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const defaultPort = "7540"

// Start запускает сервер: инициализирует БД, API, раздаёт статику
func Start() {
	// Инициализация БД
	dbFile := "scheduler.db"
	if err := db.Init(dbFile); err != nil {
		log.Fatalf("Не удалось инициализировать базу данных: %v", err)
	}
	log.Printf("База данных готова: %s", dbFile)

	// Закрытие соединения при выходе
	defer func() {
		if db.DB != nil {
			if err := db.DB.Close(); err != nil {
				log.Printf("Ошибка при закрытии БД: %v", err)
			} else {
				log.Println("Соединение с БД закрыто")
			}
		}
	}()

	// Регистрация API
	api.Init()

	// Получение порта
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = defaultPort
	}

	// Проверка наличия папки web
	webDir := "./web"
	if _, err := os.Stat(webDir); os.IsNotExist(err) {
		log.Fatalf("Папка %s не найдена", webDir)
	}

	// Раздача статики
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	// Создаём HTTP-сервер
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: nil, // использует DefaultServeMux
	}

	// Graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-c
		log.Printf("Получен сигнал %v: завершение работы...", sig)
		// Грациозное завершение с таймаутом
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("Ошибка при завершении сервера: %v", err)
		}
	}()

	// Запуск HTTP-сервера
	log.Printf("Сервер запущен на порту :%s", port)
	log.Printf("Откройте в браузере: http://localhost:%s", port)

	// Блокирующий вызов
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("Ошибка при работе сервера: %v", err)
	}

	log.Println("Сервер остановлен")
}
