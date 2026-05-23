package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	_ "modernc.org/sqlite"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	// Setup: Usar banco em memória para testes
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
