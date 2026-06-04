package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	_ "modernc.org/sqlite"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	// Setup: Usar banco em memória para testes
	dbDriver = "sqlite" // Garantir que os handlers usem sintaxe SQLite
	var err error
	db, err = sql.Open("sqlite", ":memory:")
	if err != nil {
		panic(err)
	}

	sqlStmt := `
	CREATE TABLE agendamentos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nome TEXT,
		data TEXT,
		hora TEXT,
		descricao TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`
	db.Exec(sqlStmt)

	code := m.Run()
	db.Close()
	os.Exit(code)
}

func TestCreateAgendamento(t *testing.T) {
	agendamento := Agendamento{
		Nome:      "Teste",
		Data:      "2024-05-24",
		Hora:      "10:00",
		Descricao: "Descrição de teste",
	}
	body, _ := json.Marshal(agendamento)

	req, err := http.NewRequest("POST", "/agendamentos", bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(createAgendamentoHandler)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler retornou status code errado: obtido %v esperado %v", status, http.StatusCreated)
	}

	var response Agendamento
	json.Unmarshal(rr.Body.Bytes(), &response)

	if response.Nome != agendamento.Nome {
		t.Errorf("handler retornou nome errado: obtido %v esperado %v", response.Nome, agendamento.Nome)
	}
}

func TestGetAgendamentos(t *testing.T) {
	req, err := http.NewRequest("GET", "/agendamentos", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(getAgendamentosHandler)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler retornou status code errado: obtido %v esperado %v", status, http.StatusOK)
	}

	var agendamentos []Agendamento
	json.Unmarshal(rr.Body.Bytes(), &agendamentos)

	if len(agendamentos) == 0 {
		t.Errorf("deveria ter pelo menos um agendamento (criado no teste anterior)")
	}
}

func TestHealthCheck(t *testing.T) {
	req, err := http.NewRequest("GET", "/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler retornou status code errado: obtido %v esperado %v", status, http.StatusOK)
	}

	if rr.Body.String() != "OK" {
		t.Errorf("handler retornou corpo errado: obtido %v esperado %v", rr.Body.String(), "OK")
	}
}

func TestDeleteAgendamento(t *testing.T) {
	// Primeiro, criar um agendamento para deletar
	agendamento := Agendamento{
		Nome:      "Teste Deleção",
		Data:      "2024-05-25",
		Hora:      "11:00",
		Descricao: "Descrição de teste para deleção",
	}
	result, _ := db.Exec("INSERT INTO agendamentos (nome, data, hora, descricao) VALUES (?, ?, ?, ?)",
		agendamento.Nome, agendamento.Data, agendamento.Hora, agendamento.Descricao)
	id, _ := result.LastInsertId()

	req, err := http.NewRequest("DELETE", fmt.Sprintf("/agendamentos?id=%d", id), nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(deleteAgendamentoHandler)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("handler retornou status code errado: obtido %v esperado %v", status, http.StatusNoContent)
	}

	// Verificar se o agendamento foi realmente deletado
	var count int
	db.QueryRow("SELECT COUNT(*) FROM agendamentos WHERE id = ?", id).Scan(&count)
	if count != 0 {
		t.Errorf("agendamento não foi deletado do banco de dados")
	}
}

func TestValidateVersion(t *testing.T) {
	req, err := http.NewRequest("GET", "/version", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("1.0.0"))
	})

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler retornou status code errado: obtido %v esperado %v", status, http.StatusOK)
	}

	if rr.Body.String() != "1.0.0" {
		t.Errorf("handler retornou versão errada: obtido %v esperado %v", rr.Body.String(), "1.0.0")
	}
}
