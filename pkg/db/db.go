package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

const schema = `CREATE TABLE scheduler (
id INTEGER PRIMARY KEY AUTOINCREMENT,
date CHAR(8) NOT NULL DEFAULT "",
title VARCHAR(128) NOT NULL DEFAULT "",
comment TEXT,
repeat VARCHAR(128) NOT NULL DEFAULT ""
);

CREATE INDEX date_indx ON scheduler(date);`

func Init(dbFile string) error {
	_, er := os.Stat(dbFile)              //проверяем наличие файла
	db, err := sql.Open("sqlite", dbFile) //инициализируем структуру для управления соединением (актуально для случаев есть/нет файлов)
	if err != nil {
		return err
	}
	defer db.Close()
	if er != nil {
		err := createfile(db) // если файла нет- создаем
		if err != nil {
			return err
		}
	}
	return nil
}

func createfile(db *sql.DB) error {
	fmt.Println("DB file does not exist, creating")
	if err := db.Ping(); err != nil { // проверка соединения
		return err
	}

	if _, err := db.Exec(schema); err != nil { //заливаем структуру таблицы в созданный файл
		return err
	}
	return nil
}
