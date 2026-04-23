# TODO - Simple AI System

## 🧱 Phase 1 — Setup Basic Structure

* [V] init repository
* [V] setup folder structure (cli, backend, model)
* [V] create README.md
* [V] create TODO.md

---

## 🖥️ Phase 2 — CLI (Bash)

* [V] create cli.sh
* [V] accept input parameter dari terminal
* [V] validate input tidak kosong
* [V] kirim request ke backend (curl)
* [V] tampilkan response ke terminal
* [V] handle error response

---

## ⚙️ Phase 3 — Backend (Golang)

### Basic Setup

* [ ] init go module
* [ ] setup HTTP server (port 8080)

### Endpoint

* [ ] implement POST /analyze
* [ ] parse request body
* [ ] validate input

### Service Layer

* [ ] buat service logic
* [ ] kirim request ke Python model

### Model Client

* [ ] implement HTTP client ke Python service
* [ ] handle timeout
* [ ] handle error response

### Response Mapping

* [ ] validasi output dari model
* [ ] mapping ke format standar
* [ ] return response JSON

---

## 🧠 Phase 4 — Model (Python)

### Basic Setup

* [ ] setup virtual environment
* [ ] install dependencies (Flask / FastAPI)

### Endpoint

* [ ] implement POST /predict

### Model Logic

* [ ] implement simple classifier:

  * keyword "love" → positive
  * keyword "hate" → negative
  * else → neutral

### Response

* [ ] return JSON:

  ```
  {
    "label": "...",
    "confidence": 0.x
  }
  ```

---

## 🔗 Phase 5 — Integration

* [ ] connect CLI → Backend
* [ ] connect Backend → Python model
* [ ] test end-to-end flow
* [ ] test edge cases:

  * empty input
  * invalid response
  * model down

---

## 🧪 Phase 6 — Testing

* [ ] test CLI manual
* [ ] test API via curl / Postman
* [ ] simulate model error
* [ ] validate fallback behavior

---

## ⚠️ Phase 7 — Hardening (Optional MVP+)

* [ ] add timeout ke model call
* [ ] add retry logic
* [ ] logging basic
* [ ] error standardization

---

## 🚀 Phase 8 — Improvement Ideas

* [ ] ganti model rule-based ke ML model
* [ ] tambah multiple endpoint (summarize, classify, etc)
* [ ] support async queue
* [ ] add caching layer

---

## 🧠 Notes

* Fokus ke flow, bukan akurasi model
* Pastikan setiap layer punya tanggung jawab jelas
* Jangan campur logic AI ke backend
* Jaga sistem tetap simple & observable
