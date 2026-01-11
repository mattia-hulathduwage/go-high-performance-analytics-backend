# 🚀 Go High-Performance Analytics Backend

![Go Version](https://img.shields.io/badge/go-1.20+-00ADD8?style=flat&logo=go)
![Build Status](https://img.shields.io/badge/build-passing-brightgreen)
![License](https://img.shields.io/badge/license-MIT-blue)

A robust backend engine written in Go, designed to ingest transaction datasets and serve analytics via a REST API. This project demonstrates clean architecture, concurrent data processing, and efficient memory management.

## ⚡ Key Features

* **Efficient Ingestion:** capable of reading and parsing CSV datasets efficiently.
* **Concurrent Processing:** Utilizes Go routines to handle data loading and aggregation tasks.
* **RESTful API:** Provides endpoints to query analytics data in real-time.
* **Modular Architecture:** Separation of concerns between the API layer, core engine, and data models.

---

## ⚡ Key Performance Metrics

| Metric | This Engine |
| :--- | :--- |
| **Load Time (5Million rows)** | **~2.93s** |

---

## 📂 Project Structure

```text
go-high-performance-analytics-backend/
├── cmd/
│   └── main.go              # Application entry point
├── internal/
│   ├── engine/                 # Aggregator, loader, stor
│   ├── handlers/              # Core analytic logic
│   └── models/              # Data structs and types
│
├── routes/
│   └── routes.go
│
├── data/
│   └── transactions.csv    # <--- Dataset location (Include csv file here)
│
├── tests/
│   └── engine_test.go    # <--- test cases
│
├── go.mod
└── README.md
