# STEM Question Bank Management System

A full-stack EdTech solution for managing Math & Physics questions with first-class formula rendering.

## 🚀 Features

- **Mixed Content Support**: seamlessly mix text, LaTeX formulas (block & inline), and images.
- **Rich Text Editor**: Custom Tiptap-based editor with live LaTeX preview using KaTeX.
- **Question Bank**: Organize questions by Subject, Topic, Difficulty, and Type.
- **Exam Generator**: Create random exam papers based on configurable difficulty distribution.
- **Modern Stack**: Go (Echo), Next.js 15, PostgreSQL, Tailwind CSS, Shadcn/UI.

## 🛠️ Prerequisites

- Go 1.22+
- Node.js 18+
- PostgreSQL 14+

## 🏁 Getting Started

### 1. Database Setup

Create a PostgreSQL database called `question_bank` and run the migration:

```bash
# Connect to your postgres instance
psql -U postgres

# Create database
CREATE DATABASE question_bank;

# Run the schema migration (located in backend/db/migrations/001_schema.sql)
psql -U postgres -d question_bank -f backend/db/migrations/001_schema.sql
```

### 2. Backend (Go)

```bash
cd backend

# Install dependencies
go mod tidy

# Run the server
# Default configuration: DB at localhost:5432, Server at port 8080
go run cmd/server/main.go
```

To configure environment variables, see `cmd/server/main.go`.

### 3. Frontend (Next.js)

```bash
cd frontend

# Install dependencies
npm install

# Run development server
npm run dev
```

Visit `http://localhost:3000` to access the application.

## 📚 API Documentation

Once the backend is running, basic API health check is available at:
`http://localhost:8080/health`

Core Endpoints:
- `GET /api/v1/questions` - List questions
- `POST /api/v1/questions` - Create question
- `POST /api/v1/exams/generate` - Generate exam

## 🧪 Testing

```bash
# Backend
cd backend && go test ./...

# Frontend
cd frontend && npm test
```
