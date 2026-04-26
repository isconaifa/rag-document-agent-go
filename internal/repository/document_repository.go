package repository

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
)

// DocumentRepository gerencia as operações de banco para documentos
type DocumentRepository struct {
	DB *sql.DB
}

// Construtor do Repository
func NewDocumentRepository(db *sql.DB) *DocumentRepository {
	return &DocumentRepository{DB: db}
}

// Função para salvar os metadados do documento e retornar o ID gerado
func (r *DocumentRepository) CreateDocument(title, sourceURL string) (int, error) {
	var id int
	query := `INSERT INTO documents (title, source_url) VALUES ($1, $2) RETURNING id`

	err := r.DB.QueryRow(query, title, sourceURL).Scan(&id)
	if err != nil {
		log.Printf("Erro ao salvar documento no banco: %v", err)
		return 0, err
	}
	return id, nil
}

// SaveChunk salva o texto e o vetor no banco de dados
func (r *DocumentRepository) SaveChunk(docID int, content string, embedding []float32) error {
	// Transformamos o slice de float [0.1, 0.2] em uma string formatada para o PostgreSQL: "[0.1,0.2...]"
	strValues := make([]string, len(embedding))
	for i, v := range embedding {
		strValues[i] = fmt.Sprintf("%f", v)
	}
	vectorStr := "[" + strings.Join(strValues, ",") + "]"

	query := `INSERT INTO document_chunks (document_id, content, embedding) VALUES ($1, $2, $3)`
	_, err := r.DB.Exec(query, docID, content, vectorStr)
	return err
}

func (r *DocumentRepository) GetRelatedChunks(queryVector []float32, limit int) ([]string, error) {
	// Transforma o slice de float32 em string para o Postgres: [0.1, 0.2...]
	strValues := make([]string, len(queryVector))
	for i, v := range queryVector {
		strValues[i] = fmt.Sprintf("%f", v)
	}
	vectorStr := "[" + strings.Join(strValues, ",") + "]"

	// Busca por similaridade usando o operador <=> (Cosine Distance)
	query := `
		SELECT content 
		FROM document_chunks 
		ORDER BY embedding <=> $1 
		LIMIT $2`

	rows, err := r.DB.Query(query, vectorStr, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chunks []string
	for rows.Next() {
		var content string
		if err := rows.Scan(&content); err != nil {
			return nil, err
		}
		chunks = append(chunks, content)
	}
	return chunks, nil
}
