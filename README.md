# High-Performance Analytics Backend

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![Status](https://img.shields.io/badge/status-active-success)
![Performance](https://img.shields.io/badge/performance-5M_rows_/_<3s-brightgreen)

A high-throughput backend service written in Go, designed to ingest large-scale transaction datasets, perform in-memory aggregation, and serve analytics via RESTful endpoints.

## ⚡ Performance Benchmarks
The core engine is optimized for speed and efficient memory usage. In local development environments, the ingestion engine demonstrates capability to parse and load massive datasets with minimal latency.

| Metric | Result |
| :--- | :--- |
| **Dataset Size** | 5,000,000 Rows |
| **Ingestion Time** | ~2.93 Seconds |
| **Throughput** | ~1.7 Million Rows/sec |

**Actual Startup Log:**
```text
2026/01/11 18:02:29 -- Backend Starting --
2026/01/11 18:02:32 Load Complete. Rows: 5000000. Time: 2.930655685s
2026/01/11 18:02:32 Server starting on :8080
📋 Table of Contents
Overview

Project Structure

Getting Started

Data Configuration

Running the Application

Testing

📖 Overview
This project implements a custom data ingestion engine capable of parsing large CSV datasets. It features:

Optimized Data Loading: Stream-based processing to handle large files efficiently.

In-Memory Aggregation: Fast calculation of transaction metrics.

REST API: Endpoints to query processed analytics data.

📂 Project Structure
The codebase follows the standard Golang project layout.

Plaintext
.
├── backendTest
│   ├── cmd
│   │   └── main.go           # Entry point
│   ├── data                  # Local data storage (Not in git)
│   │   └── transactions.csv  # DATASET REQUIRED HERE
│   ├── internal
│   │   ├── engine            # Core processing logic
│   │   ├── handlers          # HTTP handlers
│   │   └── models            # Data structures
│   └── ...
🚀 Getting Started
Prerequisites
Go (Version 1.21 or higher)

Git

⚠️ Data Configuration
Important: The dataset for this project (transactions.csv) exceeds 100MB and is excluded from version control via .gitignore. You must add this file manually for the service to start.

Navigate to the backend directory:

Bash
cd backendTest
Create the data directory (if it doesn't exist):

Bash
mkdir -p data
Add the Dataset: Place your source CSV file into the folder you just created.

Target Path: backendTest/data/transactions.csv

Required Format: Standard CSV with transaction headers.

🏃 Running the Application
Install Dependencies:

Bash
go mod tidy
Run the Server:

Bash
go run cmd/main.go
Verify: The server will start on the configured port (default :8080). You should see the performance logs in your terminal indicating the data load time.

🧪 Testing
To run the internal test suite:

Bash
go test ./... -v
