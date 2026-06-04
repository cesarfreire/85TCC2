package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"
)

var db *sql.DB
var dbDriver string

func initDB() {
	var err error
	dbDriver = os.Getenv("DB_DRIVER")
	if dbDriver == "" {
		dbDriver = "sqlite"
	}

	dataSourceName := os.Getenv("DATABASE_URL")

	if dbDriver == "sqlite" {
		if dataSourceName == "" {
			dataSourceName = "./agendamentos.db"
		}
		db, err = sql.Open("sqlite", dataSourceName)
	} else if dbDriver == "postgres" {
		db, err = sql.Open("postgres", dataSourceName)
	}

	if err != nil {
		log.Fatal(err)
	}

	if dbDriver == "sqlite" {
		// Configurações para evitar "database is locked"
		db.SetMaxOpenConns(1)
		_, _ = db.Exec("PRAGMA journal_mode=WAL;")
		_, _ = db.Exec("PRAGMA busy_timeout=5000;")
	}

	var sqlStmt string
	if dbDriver == "postgres" {
		sqlStmt = `
		CREATE TABLE IF NOT EXISTS agendamentos (
			id SERIAL PRIMARY KEY,
			nome TEXT,
			data TEXT,
			hora TEXT,
			descricao TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
		`
	} else {
		sqlStmt = `
		CREATE TABLE IF NOT EXISTS agendamentos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			nome TEXT,
			data TEXT,
			hora TEXT,
			descricao TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		`
	}

	_, err = db.Exec(sqlStmt)
	if err != nil {
		log.Fatalf("%q: %s\n", err, sqlStmt)
	}
}
