package main

import (
	"fmt"
	"net/http"

	"github.com/raupph/patients-orchestrator/handlers"
)

func main() {

	http.HandleFunc("POST /api/sessions", handlers.CreateSessionHandler)
	http.HandleFunc("GET /api/sessions", handlers.ListSessionsHandler)
	http.HandleFunc("POST /api/patients", handlers.CreatePatientHandler)
	http.HandleFunc("GET /api/patients", handlers.ListPatientsHandler)

	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		fmt.Printf("Server failed: %v\n", err)
	}
}
