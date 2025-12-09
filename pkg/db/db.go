// pkg/db/db.go
package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite" // драйвер SQLite
)

// Глобальная переменная для подключения к БД
var DB *sql.DB

// SQL-схема для создания таблицы и индекса
const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT '',
    title VARCHAR(255) NOT NULL,
    comment TEXT,
    repeat VARCHAR(128)
);

CREATE INDEX IF NOT EXISTS idx_date ON scheduler (date);
`

// Init инициализирует БД: открывает или создаёт файл, применяет схему
func Init(dbFile string) error {
	// Проверяем, существует ли файл базы данных
	_, err := os.Stat(dbFile)
	install := err != nil

	// Открываем соединение с БД
	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}

	// Присваиваем глобальной переменной
	DB = db

	// Если файл не существовал — создаём таблицу и индекс
	if install {
		_, err = DB.Exec(schema)
		if err != nil {
			return err
		}
	}

	return nil
}
