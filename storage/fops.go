package storage

import (
	"encoding/json"
	"io"
	"os"

	"github.com/raupph/patients-orchestrator/domain"
)

const sessionsFile string = "sessions.json"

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

func SaveSession(s domain.Session) error {

	file, err := os.OpenFile(sessionsFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	//closes the file when the function ends
	defer file.Close()

	encoder := json.NewEncoder(file)
	//converts to json and save to file
	err = encoder.Encode(s)

	if err != nil {
		return err
	}
	return nil
}

func LoadSession() ([]domain.Session, error) {
	var result []domain.Session

	//file, err := os.OpenFile(sessionsFile, os.O_CREATE|os.O_RDONLY, 0644)
	file, err := os.Open(sessionsFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	decoder := json.NewDecoder(file)

	for {
		var s domain.Session
		//Decode each block
		err = decoder.Decode(&s)
		if err != nil {
			//end of the file
			if err == io.EOF {
				break
			}
			return nil, err
		}

		result = append(result, s)
	}

	return result, nil
}
