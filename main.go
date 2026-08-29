package main

import (
	"encoding/json"
	"fmt"
	"os"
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

// func + (Receiver) + FuncName + (Parameters) + ReturnType
// func (s Session) SaveToFile() error {
// 	b, err := json.MarshalIndent(s, "", "\t")

// 	if err != nil {
// 		return err
// 	}

// 	err = os.WriteFile("sessions.json", b, 0644)

// 	if err != nil {
// 		return err
// 	}

//		fmt.Println("File Saved")
//		return nil
//	}
const sessionsFile string = "sessions.json"

func (s Session) SaveToFile() error {

	file, err := os.OpenFile(sessionsFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	//closes de file when the function ends
	defer file.Close()

	encoder := json.NewEncoder(file)
	//converts to json and save to file
	err = encoder.Encode(s)

	if err != nil {
		return err
	}
	return nil
}

func LoadSession() ([]Session, error) {
	var s Session

	os.OpenFile(sessionsFile, os.O_CREATE|os.O_WRONLY, 0644)

}

func main() {

	//var newPatient Patient

	var newNotes ClinicalNotes = ClinicalNotes{
		MainSymptom: "Arm Pain",
		PainLevel:   10,
		Procedures:  []string{"none", "none", "none"},
	}

	var newSession Session = Session{
		SessionsID: 0,
		PatientID:  123,
		Date:       time.Now(),
		Notes:      newNotes,
		RawText:    "njfsanfajfnosafoajsfnsjaonfosafnosa",
	}

	err := newSession.SaveToFile()
	if err != nil {
		fmt.Printf("Error %v", err)

	}
}
