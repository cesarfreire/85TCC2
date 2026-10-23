package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
)

func enableCORS(w *http.ResponseWriter) {
	(*w).Header().Set("Access-Control-Allow-Origin", "*")
	(*w).Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
	(*w).Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
}

func getAgendamentosHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(&w)
	if r.Method == "OPTIONS" {
		return
	}

	rows, err := db.Query("SELECT id, nome, data, hora, descricao, created_at FROM agendamentos ORDER BY data, hora")
	if err != nil {
		log.Printf("Erro ao buscar agendamentos: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var agendamentos []Agendamento
	for rows.Next() {
		var a Agendamento
		err := rows.Scan(&a.ID, &a.Nome, &a.Data, &a.Hora, &a.Descricao, &a.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		agendamentos = append(agendamentos, a)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(agendamentos)
}

func createAgendamentoHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(&w)
	if r.Method == "OPTIONS" {
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var a Agendamento
	err := json.NewDecoder(r.Body).Decode(&a)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if dbDriver == "postgres" {
		err = db.QueryRow("INSERT INTO agendamentos (nome, data, hora, descricao) VALUES ($1, $2, $3, $4) RETURNING id",
			a.Nome, a.Data, a.Hora, a.Descricao).Scan(&a.ID)
	} else {
		var result sql.Result
		result, err = db.Exec("INSERT INTO agendamentos (nome, data, hora, descricao) VALUES (?, ?, ?, ?)",
			a.Nome, a.Data, a.Hora, a.Descricao)
		if err == nil {
			id, _ := result.LastInsertId()
			a.ID = int(id)
		}
	}

	if err != nil {
		log.Printf("Erro ao inserir agendamento: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(a)
}

func deleteAgendamentoHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(&w)
	if r.Method == "OPTIONS" {
		return
	}

	if r.Method != http.MethodDelete {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "ID é obrigatório", http.StatusBadRequest)
		return
	}

	query := "DELETE FROM agendamentos WHERE id = ?"
	if dbDriver == "postgres" {
		query = "DELETE FROM agendamentos WHERE id = $1"
	}

	_, err := db.Exec(query, id)
	if err != nil {
		log.Printf("Erro ao deletar agendamento: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
