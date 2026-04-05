package main

import (
	"log"
	"net/http"
	"os"

	"github.com/agiroagnis/go-scheduler-final-project/pkg/api"
	"github.com/agiroagnis/go-scheduler-final-project/pkg/db"
)

func main() {
	// - Порт сервера  -
	// Берём из переменной окружения, по умолчанию 7540
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	// - Путь к БД -
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db" // по умолчанию в корне проекта
	}

	// - Инициализация БД -
	if err := db.Init(dbFile); err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	defer db.Close() // гарантированное закрытие при завершении
	log.Printf("Database initialized: %s", dbFile)

	// - Веб сервер -
	// Директория со статикой
	webDir := "./web"
	// Создаём файловый сервер
	fileServer := http.FileServer(http.Dir(webDir))
	// Регистрируем обработчик для ВСЕХ запросов
	http.Handle("/", fileServer)

	// - Регистрация API обработчиков (после fileServer, чтобы специфичные маршруты имели приоритет) -
	api.Init()

	// Запускаем сервер
	addr := ":" + port
	log.Printf("Server starting on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
