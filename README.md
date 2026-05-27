# Simple AI System

![Go](https://img.shields.io/badge/Go-1.24-00ADD8?style=flat-square&logo=go&logoColor=white)
![Python](https://img.shields.io/badge/Python-3.11-3776AB?style=flat-square&logo=python&logoColor=white)
![Bash](https://img.shields.io/badge/Bash-CLI-4EAA25?style=flat-square&logo=gnubash&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat-square&logo=docker&logoColor=white)

Multi-language AI pipeline demonstrating layered architecture: **Bash CLI → Go Backend → Python Model**.

---

## Architecture

```
┌──────────────┐         ┌──────────────┐         ┌──────────────┐
│   CLI (Bash) │─ HTTP ─▶│ Backend (Go) │─ HTTP ─▶│ Model (Python)│
│   User Input │         │  Validation  │         │ Classification│
└──────────────┘         │  + Mapping   │         └──────────────┘
                         └──────────────┘
```

### How It Works

1. User runs CLI: `./cli.sh "I love this product"`
2. CLI sends `POST /analyze` to Go backend
3. Backend validates input, forwards to Python model (`POST /predict`)
4. Model classifies text (keyword-based), returns label + confidence
5. Backend validates model output, maps to standard response
6. CLI displays result to user

### Design Principles

- **Backend is source of truth** — validates both input AND model output
- **Model is replaceable** — swap keyword-based for ML model without changing backend
- **Each layer has one job** — CLI = UX, Backend = orchestration, Model = processing
- **Fail gracefully** — backend returns clear errors when model is down

---

## Tech Stack

| Layer | Technology | Port |
|-------|-----------|------|
| CLI | Bash (curl) | - |
| Backend | Go 1.24 (stdlib net/http) | 8080 |
| Model | Python 3.11 (Flask) | 5000 |
| Container | Docker Compose | - |

---

## Project Structure

```
learn-ai/
├── cli/
│   └── cli.sh              # Bash CLI — input validation, HTTP call, output
├── backend/
│   ├── main.go             # Go HTTP server — validation, model client, response mapping
│   ├── go.mod
│   └── Dockerfile
├── model/
│   ├── app.py              # Flask server — keyword-based text classifier
│   ├── requirements.txt
│   └── Dockerfile
├── docker-compose.yml      # All 3 services
├── Makefile
└── README.md
```

---

## API Contract

### POST /analyze (Backend)

**Request:**
```json
{"input": "I love this product"}
```

**Response (success):**
```json
{"status": "success", "data": {"label": "positive"}}
```

**Response (error):**
```json
{"status": "error", "message": "input is required"}
```

### POST /predict (Model)

**Request:**
```json
{"input": "I love this product"}
```

**Response:**
```json
{"label": "positive", "confidence": 0.65}
```

---

## Model Behavior

Simple keyword-based classifier (intentionally simple — focus is on architecture):

| Keywords | Label | Example |
|----------|-------|---------|
| love, great, amazing, good, excellent | positive | "I love this" |
| hate, bad, terrible, awful, horrible | negative | "This is terrible" |
| (none matched) | neutral | "The sky is blue" |

---

## Quick Start

### Option 1: Docker Compose (recommended)

```bash
docker compose up -d --build

# Test
./cli/cli.sh "I love this product"
```

### Option 2: Run manually

**Terminal 1 — Model:**
```bash
cd model
pip install -r requirements.txt
python app.py
```

**Terminal 2 — Backend:**
```bash
cd backend
go run main.go
```

**Terminal 3 — CLI:**
```bash
cd cli
chmod +x cli.sh
./cli.sh "I love this product"
```

---

## Available Commands

```bash
make run-model      # Start Python model (port 5000)
make run-backend    # Start Go backend (port 8080)
make run-cli TEXT="I love this"  # Run CLI
make infra-up       # Start all via Docker Compose
make infra-down     # Stop all
```

---

## Error Handling

| Scenario | Backend Response |
|----------|-----------------|
| Empty input | 422: "input is required" |
| Invalid JSON | 400: "invalid request body" |
| Model down | 502: "model service unavailable" |
| Model returns invalid | 502: "model returned invalid response" |

---

## Future Improvements

- Replace keyword classifier with ML model (e.g., sentiment BERT)
- Add retry + circuit breaker for model calls
- Add structured logging
- Add caching layer (same input = same result)
- Support async processing for batch inputs

---

## License

MIT
