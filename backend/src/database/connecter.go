package database

import (
	"database/sql"
	"fmt"
	"qr-stock-service/src/utils"

	_ "github.com/mattn/go-sqlite3"
)

var logger = utils.NewLogger("")
var DB *sql.DB

func Connect(dsn string) {
	var err error
	DB, err = sql.Open("sqlite3", dsn)
	if err != nil {
		logger.Error(fmt.Sprintf("[Database] Failed to open SQLite3: %v", err), nil)
	}

	if err = DB.Ping(); err != nil {
		logger.Error(fmt.Sprintf("[Database] Failed to connect to SQLite3: %v", err), nil)
	}

	DB.SetMaxOpenConns(1)
	logger.Info(fmt.Sprintf("[Database] SQLite3 connected: %s", dsn), nil)
}

func GetDBStatus() string {
	if DB == nil {
		return "not connected"
	}
	if err := DB.Ping(); err != nil {
		return "disconnected"
	}
	return "connected"
}
