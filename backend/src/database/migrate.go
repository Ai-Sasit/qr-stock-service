package database

import "log"

func Migrate() {
	_, err := DB.Exec(`
		CREATE TABLE IF NOT EXISTS products (
			id   INTEGER PRIMARY KEY AUTOINCREMENT,
			code TEXT    NOT NULL UNIQUE
		);
	`)
	if err != nil {
		log.Fatalf("[Database] Migration failed: %v", err)
	}
	log.Println("[Database] Migration completed")
}
