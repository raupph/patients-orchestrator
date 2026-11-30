package domain

import "time"

type Patient struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	CPF       string `json:"cpf"`
	Anamnesis string `json:"anamnesis"`
}

type ClinicalNotes struct {
	MainSymptom string   `json:"main_symtoms"`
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
