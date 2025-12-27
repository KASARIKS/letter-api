package db

import "database/sql"

const lettersTable = "CREATE TABLE IF NOT EXISTS letters (" +
	"id INTEGER PRIMARY KEY AUTOINCREMENT," +
	"name TEXT NOT NULL," +
	"isLetter BOOLEAN NOT NULL" +
	");"

func createTables(db *sql.DB) error {
	if _, err := db.Exec(lettersTable); err != nil {
		return err
	}

	return nil
}
