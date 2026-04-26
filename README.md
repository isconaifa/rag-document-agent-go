# 🧠 Golang RAG Document Assistant (PoC)

Este projeto é uma Prova de Conceito (PoC) de um Agente de Inteligência Artificial baseado na arquitetura **RAG (Retrieval-Augmented Generation)**. Desenvolvido inteiramente em **Golang**, o sistema permite a ingestão de documentos PDF, transformação de texto em vetores (*Embeddings*) e a realização de perguntas sobre o conteúdo, fornecendo respostas precisas e contextualizadas.

## 🎯 Arquitetura e Fluxo de Dados

O sistema foi desenhado para validar a lógica de busca semântica e geração de texto:

**Ingestão de Dados (`/ingest`):**
* Recebe um arquivo PDF via upload (`multipart/form-data`).
* Extrai o texto e realiza o particionamento (*Chunking*) para manter o contexto sem estourar os limites de tokens.
* Envia os blocos para a API do Google Gemini (`gemini-embedding-001`) gerando vetores de **768 dimensões**.
* Armazena os dados no **PostgreSQL** com a extensão **pgvector**.

**Busca e Geração (`/ask`):**
* Vetoriza a pergunta do usuário.
* Realiza uma busca por similaridade de cosseno no banco de dados para recuperar os 5 trechos mais relevantes.
* Injeta esses trechos em um prompt estruturado para o modelo **Gemini 1.5/2.5 Flash**.
* Retorna uma resposta fundamentada exclusivamente no documento fornecido.

## 🛠️ Tecnologias Utilizadas

* **Linguagem:** Golang (Go)
* **Framework Web:** Gin-Gonic
* **Banco de Dados:** PostgreSQL + pgvector
* **IA & LLM:** Google Gemini API (Novo SDK `google.golang.org/genai`)
* **Processamento de PDF:** `github.com/ledongthuc/pdf`

## ⚙️ Como Executar o Projeto

### 1. Configuração do Banco de Dados (SQL)
Execute os comandos abaixo no seu PostgreSQL para habilitar vetores e criar a estrutura:

```sql
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE documents (
    id SERIAL PRIMARY KEY,
    filename VARCHAR(255) NOT NULL,
    url VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE document_chunks (
    id SERIAL PRIMARY KEY,
    document_id INT REFERENCES documents(id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    embedding VECTOR(768)
);
```

### 2. Variáveis de Ambiente (.env)
Crie um arquivo `.env` na raiz do projeto com suas credenciais:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=seu_usuario
DB_PASSWORD=sua_senha
DB_NAME=seu_banco
GEMINI_API_KEY=sua_chave_do_google_ai_studio
```

### 3. Execução

```bash
go mod tidy
go run cmd/api/main.go
```

## 🚀 Endpoints e Exemplos Reais

### 📥 Ingestão de Documento
**POST** `/ingest`  
Envia um PDF (ex: currículo ou contrato) para o campo `file`.

**Resposta:**
```json
{
  "message": "PDF processado! ID: 1. 12 pedaços vetorizados."
}
```

### 💬 Chat com o Documento
**POST** `/ask`  
**Body:** `{"question": "Quais as tecnologias que o Francisco domina?"}`

**Exemplo de Resposta Real Gerada:**
```json
{
  "answer": "Com base no contexto fornecido, as linguagens que Francisco Naifa demonstra ter o maior domínio para desenvolvimento backend são **Golang** e **Java**.\n\n1.  **Golang:** Experiência profissional comprovada no TCE-MT com desenvolvimento de APIs performáticas e uso de frameworks como Gin-Gonic e Go-Chi.\n2.  **Java:** Investimento em especialização acadêmica (Pós-graduação de 720h) e proficiência em Spring Boot.\n3.  **Frontend:** Forte domínio em Angular e TypeScript para interfaces responsivas."
}
```

## 👨‍💻 Autor
Projeto desenvolvido por **Francisco Naifa** como parte de portfólio técnico em Engenharia de Software e Inteligência Artificial.