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

	// Configurações para evitar "database is locked"
	db.SetMaxOpenConns(1)
	_, _ = db.Exec("PRAGMA journal_mode=WAL;")
	_, _ = db.Exec("PRAGMA busy_timeout=5000;")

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
