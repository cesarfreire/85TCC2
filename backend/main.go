package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	initDB()
	defer db.Close()

	http.HandleFunc("/agendamentos", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			getAgendamentosHandler(w, r)
		} else if r.Method == http.MethodPost {
			createAgendamentoHandler(w, r)
		} else if r.Method == http.MethodDelete {
			deleteAgendamentoHandler(w, r)
		} else if r.Method == http.MethodOptions {
			enableCORS(&w)
		} else {
			http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		}
	})

	// endpoit healthcheck
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	filePath := "./version.txt"
	// endpoint version
	http.HandleFunc("/version", func(w http.ResponseWriter, r *http.Request) {
		enableCORS(&w)
		data, err := os.ReadFile(filePath)
		if err != nil {
			http.Error(w, fmt.Sprintf("Error reading file: %v", err), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		w.Write(data)
	})

	// get port from env
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("Servidor rodando na porta " + port + "...")
	log.Fatal(http.ListenAndServe(":" + port, nil))
}
