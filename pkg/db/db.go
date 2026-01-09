package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const schema = `CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR(128) NOT NULL DEFAULT "",
    comment TEXT,
    repeat VARCHAR(128) NOT NULL DEFAULT ""
);

CREATE INDEX IF NOT EXISTS date_indx ON scheduler(date);`

func Init(dbFile string) error {
	var err error
	db, err = sql.Open("sqlite", dbFile) // Открываем или создаем файл БД
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// Проверяем соединение
	err = db.Ping()
	if err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	//создаем таблицу, а IF NOT EXISTS защитит от дубля
	err = createTables(db)
	if err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}
	return nil
}

func createTables(db *sql.DB) error {
	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to execute schema: %w", err)
	}
	return nil
}

func Close() { //вызывается из main.go по defer
	if db != nil {
		db.Close()
	}
}
