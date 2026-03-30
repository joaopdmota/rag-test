# World Cup Brazil RAG API

## Visão Geral

Este projeto implementa um sistema de **RAG (Retrieval-Augmented Generation)** para responder perguntas em linguagem natural sobre a história do Brasil nas Copas do Mundo, utilizando documentos armazenados no Google Drive como fonte de dados.

O sistema é construído com foco em **arquitetura limpa (Clean Architecture)**, **DDD (Domain-Driven Design)**, baixo acoplamento e alta testabilidade, simulando um sistema de conhecimento corporativo.

O objetivo não é apenas responder perguntas, mas construir uma arquitetura de RAG desacoplada, extensível e pronta para evoluir para produção.

---

## 🚀 Como Rodar o Projeto (Quick Start)

Para subir o sistema completo pela primeira vez, siga esta sequência:

1.  **Subir o Ambiente**:
    ```bash
    make up
    ```
2.  **Configurar o Banco**: (Cria a extensão vetorial e as tabelas)
    ```bash
    make migrate
    ```
3.  **Baixar o Modelo de IA**: (Necessário apenas na primeira vez)
    ```bash
    make ollama-pull
    ```
4.  **Alimentar a Base**: (Interface interativa para escolher arquivos do Drive)
    ```bash
    make index-cli
    ```

> [!NOTE]
> Antes de rodar o `make index-cli`, certifique-se de que você configurou o arquivo `credentials.json` conforme o [Guia de Configuração do Google Drive](#guia-de-configuração-google-drive).

---

## O que é RAG?


RAG (Retrieval-Augmented Generation) é uma arquitetura onde:

1. O sistema **busca informações relevantes** em uma base de conhecimento (Retrieval).
2. Essas informações são enviadas como **contexto para um LLM**.
3. O LLM gera a resposta com base nesse contexto (Generation).

Fluxo simplificado:

```
Pergunta -> Busca (Vector DB) -> Contexto -> LLM -> Resposta
```

Sem a etapa de busca, o modelo responde apenas com conhecimento geral.
Com RAG, o modelo responde com base nos **documentos do sistema**.

---

## Arquitetura do Sistema

O sistema foi dividido em três grandes partes:

```
                +----------------------+
                |    Google Drive      |
                |  (Source of Truth)   |
                +----------+-----------+
                           |
                           v
                +----------------------+
                |   Ingestion Service  |
                |  (Indexação)         |
                +----------+-----------+
                           |
                           v
                +----------------------+
                |     Vector Store     |
                |     (pgvector)       |
                +----------+-----------+
                           |
                           v
                +----------------------+
                |  Retrieval + LLM     |
                |     (RAG API)        |
                +----------+-----------+
                           |
                           v
                        Cliente
```

---

## Responsabilidades de Cada Parte

| Componente   | Responsabilidade                                         |
| ------------ | -------------------------------------------------------- |
| Google Drive | Armazenar os documentos (fonte de verdade)               |
| Ingestion    | Ler documentos, extrair texto, gerar chunks e embeddings |
| Vector Store | Armazenar embeddings e permitir busca semântica          |
| Retrieval    | Buscar chunks relevantes                                 |
| LLM          | Gerar respostas                                          |
| API          | Expor endpoints para indexação e perguntas               |

---

## Clean Architecture

O projeto segue os princípios de Clean Architecture, separando:

```
/internal
  /domain          -> Entidades e regras de negócio
  /application     -> Casos de uso
  /infrastructure  -> Implementações externas (Drive, DB, LLM)
  /interfaces      -> HTTP / Controllers
```

### Domínio

Contém as entidades principais:

* Document
* DocumentVersion
* Chunk
* Question
* Answer
* SourceReference

O domínio **não depende** de banco, Google Drive ou LLM.

---

### Application (Use Cases)

Casos de uso principais:

| Use Case        | Descrição                         |
| --------------- | --------------------------------- |
| IndexDocuments  | Indexa documentos do Google Drive |
| ReindexDocument | Reindexa um documento alterado    |
| AskQuestion     | Responde perguntas usando RAG     |
| ListDocuments   | Lista documentos indexados        |

---

### Infrastructure

Implementações concretas:

| Interface       | Implementação    |
| --------------- | ---------------- |
| DocumentSource  | Google Drive API |
| Embedder        | Ollama / OpenAI  |
| ChatModel       | Ollama / OpenAI  |
| ChunkRepository | Postgres         |
| VectorStore     | pgvector         |

---

### Interfaces (HTTP)

Endpoints da API:

| Método | Endpoint        | Descrição                          |
| ------ | --------------- | ---------------------------------- |
| POST   | /index          | Indexar documentos do Google Drive |
| POST   | /ask            | Fazer pergunta                     |
| GET    | /documents      | Listar documentos                  |
| DELETE | /documents/{id} | Remover documento do índice        |

---

## Fluxo de Indexação (Ingestion)

```
Google Drive -> Baixar arquivo -> Extrair texto -> Chunk ->
Embedding -> Salvar no banco vetorial
```

A indexação é **idempotente**, ou seja:

* Se o documento não mudou, não reindexa
* Se mudou, cria nova versão

---

## Fluxo de Pergunta (RAG)

```
Pergunta
  -> Gerar embedding da pergunta
  -> Buscar chunks similares
  -> Montar contexto
  -> Enviar para LLM
  -> Retornar resposta + fontes
```

A resposta sempre deve conter as **fontes** utilizadas.

Exemplo de resposta:

```json
{
  "answer": "O Brasil foi campeão em 2002 com o técnico Felipão.",
  "sources": [
    {
      "document": "brasil-copas.md",
      "chunk": 42
    }
  ]
}
```

---

## Modelo de Dados (Resumo)

### documents

* id
* name
* drive_file_id
* hash
* created_at
* updated_at

### document_versions

* id
* document_id
* version_hash
* indexed_at

### chunks

* id
* document_version_id
* content
* embedding
* metadata
* chunk_index

---

## Decisões Arquiteturais Importantes

| Decisão                            | Motivo                             |
| ---------------------------------- | ---------------------------------- |
| Google Drive como fonte de verdade | Separar armazenamento de indexação |
| Ingestion separado do Retrieval    | Permite escalar indexação          |
| Uso de pgvector                    | Simplicidade e controle            |
| Clean Architecture                 | Baixo acoplamento                  |
| Versionamento de documentos        | Reindex seguro                     |
| Respostas com fonte                | Auditabilidade                     |
| API-first                          | Permite múltiplos clientes         |

---

## Possíveis Evoluções

* Hybrid Search (Vector + BM25)
* Re-ranking
* Metadata filtering
* Interface web
* Indexação automática (cron)
* Suporte a múltiplos usuários
* Controle de acesso por documento
* Observabilidade (OpenTelemetry)
* Cache de embeddings
* Avaliação de respostas (RAGAS)

---

## Objetivo do Projeto

Este projeto tem como objetivo servir como **estudo de arquitetura para sistemas com IA**, abordando:

* RAG
* Data Ingestion
* Vector Search
* LLM Integration
* Clean Architecture
* DDD
* Observabilidade
* Escalabilidade
* Baixo acoplamento

O foco é arquitetura e design de sistema, não apenas uso de modelos de IA.

---

## Guia de Configuração: Google Drive

Para o sistema conseguir ler seus documentos, siga estes passos:

1.  **Habilitar API**: Vá ao [Google Cloud Console](https://console.cloud.google.com/), crie um projeto e ative a **Google Drive API**.
2.  **Criar Credencial**: Vá em *Credentials* -> *Create Credentials* -> **Service Account**.
3.  **Gerar Chave**: Na conta criada, vá em *Keys* -> *Add Key* -> *Create new key* (**JSON**).
    *   Renomeie o arquivo baixado para `credentials.json` e coloque na raiz do projeto.
4.  **Compartilhar Pasta**: Copie o e-mail da Service Account (no JSON é o `client_email`) e **compartilhe a pasta do seu Drive** com este e-mail (permissão de Leitor/Viewer).
5.  **Validar Conexão**:
    ```bash
    curl http://localhost:8080/documents
    ```
6.  **Indexar Dados**:
    ```bash
    curl -X POST http://localhost:8080/index \
         -H "Content-Type: application/json" \
         -d '{"folder_id": "ID_DA_SUA_PASTA"}'
    ```

---

## Tecnologias Utilizadas

* Go
* PostgreSQL
* pgvector
* Google Drive API
* Ollama (LLM local)
* OpenTelemetry
* Docker

---

## Autor

Projeto desenvolvido como estudo de arquitetura de sistemas RAG e sistemas distribuídos.
