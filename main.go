package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type Patient struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
	CPF   string `json:"cpf"`
}

type ClinicalNotes struct {
	MainSymptom string   `json:"mains_symtom"`
	PainLevel   int      `json:"pain_level"`
	Procedures  []string `json:"procedures"`
}

type Session struct {
	SessionsID int           `json:"session_id"`
	PatientID  int           `json:"patient_id"`
	Date       time.Time     `json:"date"`
	Notes      ClinicalNotes `json:"clinical_notes"`
	RawText    string        `json:"raw_text"`
}

func main() {

	var newPatient Patient

	newPatient = Patient{
		ID:    123,
		Name:  "Jonh Doe",
		Phone: "051 123321",
		CPF:   "00000000",
	}

	var newNotes ClinicalNotes = ClinicalNotes{
		MainSymptom: "Arm Pain",
		PainLevel:   10,
		Procedures:  []string{"none", "none", "none"},
	}
	var newSession Session
	newSession = Session{
		SessionsID: 0,
		PatientID:  123,
		Date:       time.Now(),
		Notes:      newNotes,
		RawText:    "njfsanfajfnosafoajsfnsjaonfosafnosa",
	}

	fmt.Printf("%+v\n", newPatient)
	var result []byte
	var err error

	result, err = json.Marshal(newPatient)
	if err != nil {
		fmt.Printf("Marshal err: %v", err)
		return
	}

	result2, err := json.Marshal(newSession)

	if err != nil {
		fmt.Printf("Marshal err: %v", err)
		return
	}

	fmt.Println(string(result2))

	fmt.Println(string(result))
}
