package main

import (
	"fmt"
	"net/http"
)

// ---------------------------------------------------------
// 1. HANDLERS (As funções que executam a lógica)
// Em C, seriam funções normais. Aqui, elas sempre recebem dois ponteiros:
// - w (ResponseWriter): Onde você escreve a resposta que vai voltar pra tela do usuário.
// - r (Request): Onde você lê os dados que o usuário enviou (ex: nome do paciente).
// ---------------------------------------------------------

func listPatientsHandler(w http.ResponseWriter, r *http.Request) {
	// Aqui no futuro faremos um SELECT no SQLite
	fmt.Println("Alguém pediu a lista de pacientes!")                      // Isso aparece no seu terminal
	fmt.Fprintf(w, "Aqui vai aparecer a lista de pacientes da sua sogra.") // Isso vai pro navegador
}

func createPatientHandler(w http.ResponseWriter, r *http.Request) {
	// Aqui no futuro faremos um INSERT no SQLite
	fmt.Println("Alguém quer cadastrar um paciente!")
	fmt.Fprintf(w, "Aqui vamos receber os dados e salvar no banco.")
}

// ---------------------------------------------------------
// 2. MAIN (O Maestro)
// ---------------------------------------------------------

func main() {
	// Criamos o nosso "Roteador" (o switch/case da web)
	mux := http.NewServeMux()

	// Cadastramos as rotas. Dizemos qual URL chama qual função.
	mux.HandleFunc("/patients", listPatientsHandler)
	mux.HandleFunc("/patients/create", createPatientHandler)

	// Configuração do servidor
	port := ":8080"
	fmt.Printf("Servidor de Pacientes subindo na porta %s...\n", port)
	fmt.Println("Pressione Ctrl+C para desligar.")

	// Iniciamos o loop infinito que escuta a rede.
	// Passamos a porta e o nosso Roteador (mux).
	err := http.ListenAndServe(port, mux)
	if err != nil {
		fmt.Printf("Erro fatal ao iniciar o servidor: %v\n", err)
	}
}
