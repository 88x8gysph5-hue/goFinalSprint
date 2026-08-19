package db

import (
	"database/sql"
	"errors"
	"os"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const schema = `
CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT '' ,
    title VARCHAR(128) NOT NULL DEFAULT '',
    comment TEXT NOT NULL DEFAULT '',
    repeat VARCHAR(128) NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS id_date ON scheduler (date);`

func Init(dbFile string) error {
	_, err := os.Stat(dbFile)
	install := errors.Is(err, os.ErrNotExist)
	db, err = sql.Open("sqlite", dbFile) // не открывает файл а создает менеджера который будет управлять файлом но при этом он даже не проверяет сушествует ли он (благодаря менеджеру можно запускать паралельно несколько запросов к бд)
	if err != nil {
		return err
	}

	if err = db.Ping(); err != nil { //. проверка на работоспособность базы данных менеджером(если файла нет то он создаест его)
		return err
	}
	if install {
		_, err = db.Exec(schema)
		if err != nil {
			return err
		}
	}
	return nil

}
