package main

import (
	"fmt"
	"log"
	"os"

	"legal-rag-agent/internal/database"
	"legal-rag-agent/internal/routes"

	"github.com/joho/godotenv"
)

func main() {
	// 1. Carrega as variáveis de ambiente do arquivo .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Aviso: Arquivo .env não encontrado, utilizando variáveis de ambiente do sistema.")
	}

	// 2. Inicializa o Banco de Dados
	db := database.InitDB()
	defer db.Close()

	// 3. Configura o Roteador (Gin)
	// Passamos o 'db' para o SetupRouter para que as futuras rotas
	// possam fazer consultas ao banco de dados.
	r := routes.SetupRouter(db)

	// 4. Define a porta e inicia o servidor
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("Agente Jurídico Online! Servidor rodando na porta :%s\n", port)

	// Inicia o servidor
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Erro ao iniciar o servidor: %v", err)
	}
}
