package db

import (
	"database/sql"
	"fmt"
	"os"
)

const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date TEXT NOT NULL,
    title VARCHAR(255) NOT NULL,
    comment TEXT,
    repeat VARCHAR(128)
);
CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler(date);
`

var DB *sql.DB

func InitDB(dbFile string) error {
	_, err := os.Stat(dbFile)
	fileExists := !os.IsNotExist(err)

	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("Ошибка при проверке файла: %w", err)
	}

	DB, err = sql.Open("sqlite3", dbFile)
	if err != nil {
		return fmt.Errorf("Не удалось открыть соединение с БД: %w", err)
	}

	if err := DB.Ping(); err != nil {
		return fmt.Errorf("Не удалось подключиться к БД: %w", err)
	}

	if !fileExists {
		_, err := DB.Exec(schema)
		if err != nil {
			return fmt.Errorf("Не удалось создать таблицу и индекс: %w", err)
		}
	}

	return nil
}
