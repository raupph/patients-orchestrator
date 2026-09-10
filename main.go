package main

import (
	"fmt"
	"time"

	"github.com/raupph/patients-orchestrator/domain"
	"github.com/raupph/patients-orchestrator/storage"
)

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

func main() {

	var newNotes domain.ClinicalNotes = domain.ClinicalNotes{
		MainSymptom: "Arm Pain",
		PainLevel:   10,
		Procedures:  []string{"none", "none", "none"},
	}

	var newSession domain.Session = domain.Session{
		SessionsID: 0,
		PatientID:  123,
		Date:       time.Now(),
		Notes:      newNotes,
		RawText:    "njfsanfajfnosafoajsfnsjaonfosafnosa",
	}

	err := storage.SaveSession(newSession)
	if err != nil {
		fmt.Printf("Error %v", err)

	}

	allSessions, err := storage.LoadSession()
	if err != nil {
		fmt.Printf("Error %v", err)
	}
	fmt.Printf("Sessões carregadas:\n%+v\n", allSessions)
}
