package internal

import (
	"database/sql"
	"log"

	"git.mmeiblog.cn/mei/FatMonitor/configs"
)

func HandleSqlConnection() *sql.DB {
	db, err := sql.Open("sqlite3", configs.DB_PATH)
	if err != nil {
		log.Fatal(err)
	}
	return db
}
