# Simple AI System (CLI → Backend → Model)

## 🧠 Overview

Project ini adalah implementasi sederhana arsitektur AI dengan 3 layer utama:

1. **CLI (Bash Script)**

   * Entry point dari user
   * Mengirim input ke backend

2. **Backend (Golang)**

   * Handle request dari CLI
   * Validasi input
   * Kirim ke AI model
   * Mapping response ke format yang konsisten

3. **Model (Python)**

   * AI processing sederhana (contoh: text classification)
   * Return hasil dalam bentuk JSON

---

## 🏗️ Architecture

```
[CLI (bash)]
      ↓
[Backend (Golang API)]
      ↓
[Python Model Service]
      ↓
[Response JSON]
```

---

## ⚙️ How It Works

1. User menjalankan CLI:

   ```
   ./cli.sh "I love this product"
   ```

2. CLI kirim request ke backend:

   ```
   POST /analyze
   ```

3. Backend:

   * validasi input
   * forward ke Python model

4. Python model:

   * proses input
   * return hasil

5. Backend:

   * validasi output
   * mapping response

6. CLI:

   * tampilkan hasil ke user

---

## 📦 Project Structure

```
.
├── cli/
│   └── cli.sh
│
├── backend/
│   ├── main.go
│   ├── handler.go
│   ├── service.go
│   └── client_model.go
│
├── model/
│   ├── app.py
│   ├── model.py
│   └── requirements.txt
│
└── README.md
```

---

## 🚀 Running the System

### 1. Run Python Model

```
cd model
pip install -r requirements.txt
python app.py
```

Model akan jalan di:

```
http://localhost:5000
```

---

### 2. Run Backend (Golang)

```
cd backend
go run main.go
```

Backend akan jalan di:

```
http://localhost:8080
```

---

### 3. Run CLI

```
cd cli
chmod +x cli.sh
./cli.sh "I love this product"
```

---

## 🔌 API Contract

### POST /analyze

#### Request

```json
{
  "input": "I love this product"
}
```

#### Response

```json
{
  "status": "success",
  "data": {
    "label": "positive"
  }
}
```

---

## 🧩 Model Behavior (Simple)

Model Python hanya melakukan:

* keyword-based classification
* contoh:

  * "love" → positive
  * "hate" → negative

👉 Ini sengaja dibuat sederhana untuk fokus ke arsitektur, bukan akurasi.

---

## ⚠️ Design Principles

* Backend adalah source of truth
* Jangan percaya AI output 100%
* Gunakan AI hanya untuk processing
* Keep system deterministic di luar AI

---

## 🔥 Future Improvements

* ganti rule-based model ke ML model
* tambah logging & monitoring
* tambah retry & timeout
* caching response AI
* support async processing
