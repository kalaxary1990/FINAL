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
	"path/filepath"
	"syscall"
	"time"
)

const defaultPort = "7540"

func Start() {
	dbFile := "scheduler.db"

	if err := os.MkdirAll(filepath.Dir(dbFile), 0755); err != nil {
		log.Fatalf("Не удалось создать директорию для БД: %v", err)
	}

	if err := db.Init(dbFile); err != nil {
		log.Fatalf("Не удалось инициализировать базу данных: %v", err)
	}
	log.Printf("База данных готова: %s", dbFile)

	defer func() {
		if db.DB != nil {
			if err := db.DB.Close(); err != nil {
				log.Printf("Ошибка при закрытии БД: %v", err)
			} else {
				log.Println("Соединение с БД закрыто")
			}
		}
	}()

	api.Init()

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = defaultPort
	}

	webDir := "./web"
	if _, err := os.Stat(webDir); os.IsNotExist(err) {
		log.Fatalf("Папка %s не найдена", webDir)
	}

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: nil,
	}

	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-c
		log.Printf("Получен сигнал %v: завершение работы...", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("Ошибка при завершении сервера: %v", err)
		}
	}()

	log.Printf("Сервер запущен на порту :%s", port)
	log.Printf("Откройте в браузере: http://localhost:%s", port)

	srv.Handler = corsMiddleware(http.DefaultServeMux)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("Ошибка при работе сервера: %v", err)
	}

	log.Println("Сервер остановлен")
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("→ %s %s", r.Method, r.URL.Path)

		defer func() {
			if err := recover(); err != nil {
				log.Printf("❌ PANIC: %v\n", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()

		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			return
		}

		next.ServeHTTP(w, r)
	})
}
