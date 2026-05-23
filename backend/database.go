package main

import (
	"database/sql"
	_ "modernc.org/sqlite"
	"log"
)

var db *sql.DB

func initDB() {
	var err error
	db, err = sql.Open("sqlite", "./agendamentos.db")
	if err != nil {
		log.Fatal(err)
	}

	sqlStmt := `
	CREATE TABLE IF NOT EXISTS agendamentos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nome TEXT,
		data TEXT,
		hora TEXT,
		descricao TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`
	_, err = db.Exec(sqlStmt)
	if err != nil {
		log.Fatalf("%q: %s\n", err, sqlStmt)
	}
}
