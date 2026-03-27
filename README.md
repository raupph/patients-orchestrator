# pacients-orchestrator

/care-tracker (ou o nome que você escolher)
├── patient-service/         <-- O seu 1º Microsserviço
│   ├── main.go              <-- O "int main()" específico deste serviço
│   ├── Dockerfile           <-- A receita para o Docker/K8s rodar isso no futuro
│   ├── go.mod               <-- O gerenciador de pacotes isolado
│   └── patients.db          <-- O banco de dados exclusivo dele
├── record-service/          <-- O seu 2º Microsserviço
│   ├── main.go
│   ├── Dockerfile
│   ├── go.mod
│   └── records.db
└── k8s/                     <-- Onde os manifestos de infra do Kubernetes vão morar depois