package main

import (
	"log"
	"os"
	"multi-agent/internal/api"
	"multi-agent/internal/orchestrator"
	"multi-agent/internal/database"

	"github.com/joho/godotenv"
)

func main() {
	// Carregar variáveis de ambiente
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	// Configurar porta do servidor
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	// Inicializar conexão com database
	db, err := database.NewConnection()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Inicializar orquestrador
	orch, err := orchestrator.NewOrchestrator(db)
	if err != nil {
		log.Fatalf("Failed to create orchestrator: %v", err)
	}

	// Configurar router
	router := api.SetupRouter(orch)

	// Iniciar servidor
	log.Printf("Starting server on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}