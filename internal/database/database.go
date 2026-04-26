package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq" // Driver do Postgres
)

// InitDB conecta ao banco usando as variáveis separadas do .env
func InitDB() *sql.DB {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	sslmode := os.Getenv("DB_SSLMODE")

	// Monta a string de conexão (DSN)
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Erro ao abrir conexão: %v", err)
	}

	// Verifica se a conexão está ativa
	err = db.Ping()
	if err != nil {
		log.Fatalf("Não foi possível conectar ao banco. Verifique se o Docker está rodando. Erro: %v", err)
	}

	// Chama a função de setup
	setupDatabase(db)

	fmt.Println("Conexão estabelecida e tabelas prontas!")
	return db
}

func setupDatabase(db *sql.DB) {
	// 1. Criar extensão de vetor (pgvector)
	_, err := db.Exec("CREATE EXTENSION IF NOT EXISTS vector;")
	if err != nil {
		log.Fatalf("Erro ao criar extensão vector: %v", err)
	}

	// 2. Criar tabela de documentos
	queryDocs := `
	CREATE TABLE IF NOT EXISTS documents (
		id SERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		source_url TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = db.Exec(queryDocs)
	if err != nil {
		log.Fatalf("Erro ao criar tabela documents: %v", err)
	}

	// 3. Criar tabela de chunks
	// IMPORTANTE: vector(768) deve bater com o modelo de IA que você vai usar.
	queryChunks := `
	CREATE TABLE IF NOT EXISTS document_chunks (
		id SERIAL PRIMARY KEY,
		document_id INTEGER REFERENCES documents(id) ON DELETE CASCADE,
		content TEXT NOT NULL,
		embedding vector(768)
	);`

	_, err = db.Exec(queryChunks)
	if err != nil {
		log.Fatalf("Erro ao criar tabela document_chunks: %v", err)
	}
}
