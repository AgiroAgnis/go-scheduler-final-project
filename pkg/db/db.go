package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

// Глобальная переменная для хранения подключения к бд
var DB *sql.DB

// SQL-схема: создание таблицы и индекса
const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT '',
    title VARCHAR(255) NOT NULL DEFAULT '',
    comment TEXT,
    repeat VARCHAR(128) DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler(date);
`

// Функция Init открывает БД и создаёт таблицу при необходимости
// dbFile - путь к файлу БД (например, "scheduler.db" или "./data/scheduler.db")
func Init(dbFile string) error {
	// Проверяем, существовал ли файл до открытия БД
	_, err := os.Stat(dbFile)
	var install bool
	if err != nil {
		install = true
	}

	// Создаём или открываем БД
	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// Проверяем подключение
	if err := DB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	// Создаём схему (если файла не было)
	if install {
		_, err = DB.Exec(schema)
		if err != nil {
			return fmt.Errorf("failed to execute schema: %w", err)
		}
	}

	return nil
}

// Функция Close закрывает подключение к БД
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// Функция GetDB возвращает глобальный инстанс подключения (для хендлеров)
func GetDB() *sql.DB {
	return DB
}
