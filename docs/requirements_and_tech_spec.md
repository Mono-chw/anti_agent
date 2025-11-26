# AI Tender Matching Agent - Requirements & Technical Specification

## 1. Project Overview
The **AI Tender Matching Agent** is a Golang-based system designed to automate the analysis of tender documents (RFPs, Bidding Documents) and match them against a company's profile, past cases, and technical capabilities. The goal is to significantly reduce the time spent on reading lengthy tender documents and to provide an initial assessment of the "Win Probability" or "Suitability".

## 2. User Stories
- **Upload Tender**: As a user, I want to upload a tender document (PDF/Word) so the system can parse it.
- **Upload Knowledge**: As a user, I want to upload my company's portfolios, resumes, and past technical proposals to build a knowledge base.
- **Auto-Analysis**: As a user, I want the system to automatically extract key requirements (Budget, Deadline, Tech Stack, Qualifications) from the tender.
- **Matching & Scoring**: As a user, I want to see a matching score (0-100%) and a detailed report explaining *why* we match or do not match (e.g., "Missing ISO 27001 certification").
- **Q&A / Draft**: (Future) As a user, I want to ask questions about the tender or generate a draft response.

## 3. Functional Requirements

### 3.1 Document Ingestion
- Support formats: PDF, DOCX, TXT.
- **OCR Support**: Optional for MVP (assume text-based PDFs first).
- **Chunking**: Split long documents into semantic chunks for vector storage/processing.

### 3.2 Knowledge Base (RAG)
- Store company assets in a Vector Database.
- Metadata tagging (e.g., "Project Type: Finance", "Tech: Golang").

### 3.3 Analysis Engine (The Agent)
- **Requirement Extraction**: Use LLM to extract structured data from unstructured tender text.
    - Fields: Project Name, Budget, Delivery Time, Mandatory Qualifications, Technical Requirements.
- **Matching Logic**:
    1. **Hard Filter**: Check mandatory qualifications (e.g., "Must have CMMI5").
    2. **Soft Match**: Semantic similarity between Tender Requirements and Company Cases.
    3. **LLM Evaluation**: Ask the LLM to act as a judge: "Given Requirement X and Company Case Y, does this satisfy the requirement?"

### 3.4 API Interface
- RESTful API for frontend integration.

## 4. Technical Architecture

### 4.1 Technology Stack
- **Language**: Golang (1.21+)
- **Web Framework**: [Gin](https://github.com/gin-gonic/gin) or [Echo](https://github.com/labstack/echo)
- **LLM Integration**: [LangChainGo](https://github.com/tmc/langchaingo) or direct OpenAI/Anthropic API client.
- **Vector Database**: [Qdrant](https://qdrant.tech/) (easy to run via Docker) or [Weaviate].
- **Database**: SQLite (MVP) / PostgreSQL (Production) for storing metadata, users, and reports.
- **Document Parsing**: `unidoc` (commercial/community) or `ledongthuc/pdf` (open source) or calling an external parsing service.

### 4.2 High-Level Data Flow
1. **Upload**: User uploads `Tender.pdf`.
2. **Parse**: System extracts text -> `Raw Text`.
3. **Analyze**:
    - LLM extracts `Key Requirements` (JSON).
4. **Retrieval**:
    - For each `Requirement`, query Vector DB for relevant `Company Assets`.
5. **Reasoning**:
    - LLM compares `Requirement` vs `Retrieved Assets`.
    - Generates `Match Score` and `Reasoning`.
6. **Report**: Aggregate results into a final JSON/Markdown report.

### 4.3 Database Schema (Simplified)

**Tenders**
- `ID` (UUID)
- `Title` (String)
- `RawContentPath` (String)
- `Status` (Pending, Analyzed, Failed)
- `ExtractedRequirements` (JSONB)

**CompanyAssets**
- `ID` (UUID)
- `Content` (Text)
- `Embedding` (Vector)
- `Metadata` (JSONB)

**MatchReports**
- `ID` (UUID)
- `TenderID` (FK)
- `OverallScore` (Float)
- `Details` (JSONB) - List of requirement matches.

## 5. Development Roadmap
1. **Setup**: Go module, Docker Compose for Qdrant.
2. **Core**: PDF Parser + LLM Client.
3. **Logic**: Implement the "Extract -> Retrieve -> Evaluate" pipeline.
4. **API**: Wrap logic in HTTP endpoints.
5. **UI**: Minimal frontend to demo the flow.
