package service

import (
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"os"
	"strings"

	"legal-rag-agent/internal/repository"

	"github.com/ledongthuc/pdf"

	"google.golang.org/genai"
)

type DocumentService struct {
	Repo *repository.DocumentRepository
}

func NewDocumentService(repo *repository.DocumentRepository) *DocumentService {
	return &DocumentService{Repo: repo}
}

func (s *DocumentService) ProcessDocument(fileHeader *multipart.FileHeader, url string) (string, error) {
	if fileHeader != nil {
		file, err := fileHeader.Open()
		if err != nil {
			return "", errors.New("falha ao abrir o arquivo PDF enviado")
		}
		defer file.Close()

		// 1. Extrair o texto
		textoExtraido, err := s.extractTextFromPDF(file, fileHeader.Size)
		if err != nil {
			return "", fmt.Errorf("erro ao extrair texto do PDF: %v", err)
		}

		// 2. Fatiar o texto (Chunking)
		chunks := s.chunkText(textoExtraido, 1000)

		// 3. Salvar o Documento Principal no Banco
		docID, err := s.Repo.CreateDocument(fileHeader.Filename, "")
		if err != nil {
			return "", errors.New("falha ao registrar documento no banco")
		}

		// --- INÍCIO DA INTEGRAÇÃO COM GEMINI ---

		ctx := context.Background()
		apiKey := os.Getenv("GEMINI_API_KEY")

		client, err := genai.NewClient(ctx, &genai.ClientConfig{
			APIKey:  apiKey,
			Backend: genai.BackendGeminiAPI,
		})
		if err != nil {
			return "", fmt.Errorf("erro ao criar cliente Gemini: %v", err)
		}

		fmt.Println("Iniciando geração de embeddings com o novo SDK...")
		dim := int32(768)

		for i, text := range chunks {
			content := []*genai.Content{
				genai.NewContentFromText(text, genai.RoleUser),
			}

			// 2. Passe a configuração como QUARTO parâmetro (substituindo o nil)
			result, err := client.Models.EmbedContent(ctx, "gemini-embedding-001", content, &genai.EmbedContentConfig{
				OutputDimensionality: &dim,
			})

			if err != nil {
				fmt.Printf("Erro no chunk %d: %v\n", i, err)
				continue
			}

			if len(result.Embeddings) > 0 {
				embeddingVector := result.Embeddings[0].Values

				// O log abaixo serve para você conferir no terminal se agora veio 768
				// fmt.Printf("Chunk %d: dimensão recebida: %d\n", i, len(embeddingVector))

				err = s.Repo.SaveChunk(docID, text, embeddingVector)
				if err != nil {
					fmt.Printf("Erro ao salvar chunk %d no banco: %v\n", i, err)
				}
			}
		}

		return fmt.Sprintf("PDF processado! ID: %d. %d pedaços vetorizados.", docID, len(chunks)), nil
	}

	// ... (Resto do código de URL)
	return "", errors.New("nenhum PDF ou URL válido")
}

func (s *DocumentService) extractTextFromPDF(file multipart.File, size int64) (string, error) {
	pdfReader, err := pdf.NewReader(file, size)
	if err != nil {
		return "", err
	}

	var textBuilder strings.Builder
	numPages := pdfReader.NumPage()

	for i := 1; i <= numPages; i++ {
		page := pdfReader.Page(i)
		if page.V.IsNull() {
			continue
		}
		text, err := page.GetPlainText(nil)
		if err != nil {
			return "", err
		}
		textBuilder.WriteString(text)
		textBuilder.WriteString("\n")
	}

	return textBuilder.String(), nil
}

// chunkText divide o texto em pedaços menores baseados em parágrafos para não cortar frases ao meio
func (s *DocumentService) chunkText(text string, maxChunkSize int) []string {
	// Divide o texto inteiro pelas quebras de linha (parágrafos)
	paragraphs := strings.Split(text, "\n")

	var chunks []string
	var currentChunk strings.Builder

	for _, p := range paragraphs {
		// Limpa espaços em branco no início e fim do parágrafo
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}

		// Se adicionar este parágrafo for estourar o limite de tamanho, guardamos o chunk atual e começamos um novo
		if currentChunk.Len()+len(p) > maxChunkSize && currentChunk.Len() > 0 {
			chunks = append(chunks, currentChunk.String())
			currentChunk.Reset()
		}

		currentChunk.WriteString(p)
		currentChunk.WriteString("\n")
	}

	// Adiciona o último chunk que sobrou
	if currentChunk.Len() > 0 {
		chunks = append(chunks, strings.TrimSpace(currentChunk.String()))
	}

	return chunks
}
func (s *DocumentService) AnswerQuestion(question string) (string, error) {
	ctx := context.Background()
	client, _ := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  os.Getenv("GEMINI_API_KEY"),
		Backend: genai.BackendGeminiAPI,
	})

	// 1. Gerar o vetor da PERGUNTA (exatamente como na ingestão)
	dim := int32(768)
	content := []*genai.Content{genai.NewContentFromText(question, genai.RoleUser)}

	res, err := client.Models.EmbedContent(ctx, "gemini-embedding-001", content, &genai.EmbedContentConfig{
		OutputDimensionality: &dim,
	})
	if err != nil {
		return "", err
	}

	// 2. Buscar chunks relacionados no banco
	questionVector := res.Embeddings[0].Values
	chunks, err := s.Repo.GetRelatedChunks(questionVector, 5)
	if err != nil {
		return "", err
	}

	// 3. Criar o Contexto para o Gemini
	contextText := strings.Join(chunks, "\n---\n")
	prompt := fmt.Sprintf(`Você é um assistente jurídico. Use o contexto abaixo para responder a pergunta.
Contexto:
%s

Pergunta: %s`, contextText, question)

	// 4. Gerar resposta final (Atualizado para gemini-2.5-flash para evitar o erro 404)
	resp, err := client.Models.GenerateContent(ctx, "gemini-2.5-flash", genai.Text(prompt), nil)
	if err != nil {
		return "", err
	}

	// Para pegar o texto da resposta corretamente:
	if len(resp.Candidates) > 0 && len(resp.Candidates[0].Content.Parts) > 0 {
		// Acesse a propriedade .Text diretamente!
		return resp.Candidates[0].Content.Parts[0].Text, nil
	}

	return "Não foi possível gerar uma resposta", nil
}
