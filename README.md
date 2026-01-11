# High-Performance Analytics Backend

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![Status](https://img.shields.io/badge/status-active-success)

A high-throughput backend service written in Go, designed to ingest large-scale transaction datasets, perform in-memory aggregation, and serve analytics via RESTful endpoints.

## 📋 Table of Contents
- [Overview](#overview)
- [Project Structure](#project-structure)
- [Getting Started](#getting-started)
- [Data Configuration](#data-configuration)
- [Running the Application](#running-the-application)

## 📖 Overview
This project implements a custom data ingestion engine capable of parsing large CSV datasets. It features:
- **Optimized Data Loading:** Stream-based processing to handle large files efficiently.
- **In-Memory Aggregation:** Fast calculation of transaction metrics.
- **REST API:** Endpoints to query processed analytics data.

## 📂 Project Structure
The codebase follows the standard [Golang project layout](https://github.com/golang-standards/project-layout).

```text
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
