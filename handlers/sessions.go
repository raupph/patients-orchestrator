package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/raupph/patients-orchestrator/domain"
	"github.com/raupph/patients-orchestrator/storage"
)

func CreateSessionHandler(w http.ResponseWriter, r *http.Request) {
	var s domain.Session
	err := json.NewDecoder(r.Body).Decode(&s)

	if err != nil {
		http.Error(w, "error reading JSON", http.StatusBadRequest)
		return
	}
	fmt.Printf("Session received: %+v\n", s)
	err = storage.SaveSession(s)
	if err != nil {
		http.Error(w, "error saving session", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func ListSessionsHandler(w http.ResponseWriter, r *http.Request) {
	sessions, err := storage.LoadSessions()
	if err != nil {
		http.Error(w, "error reading session", http.StatusInternalServerError)
		return
	}
	//saying that will return a json
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(sessions)
	if err != nil {
		http.Error(w, "error encoding sessions", http.StatusInternalServerError)
		return
	}
}

func CreatePatientHandler(w http.ResponseWriter, r *http.Request) {
	var p domain.Patient
	decode := json.NewDecoder(r.Body)
	err := decode.Decode(&p)

	if err != nil {
		http.Error(w, "error reading JSON", http.StatusBadRequest)
		return
	}
	fmt.Printf("Patient received: %+v\n", p)

	err = storage.SavePatient(p)
	if err != nil {
		http.Error(w, "error saving Patient", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func ListPatientsHandler(w http.ResponseWriter, r *http.Request) {
	patients, err := storage.LoadPatients()
	if err != nil {
		http.Error(w, "error reading patients", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")

	err = json.NewEncoder(w).Encode(patients)
	if err != nil {
		http.Error(w, "error encoding patients", http.StatusInternalServerError)
		return
	}
}
