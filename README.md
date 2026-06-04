# 🧮 Calculator-Gin

A simple RESTful Calculator API built with **Go (Golang)** and **Gin Framework**. This project provides basic arithmetic operations through HTTP endpoints and serves as a practical introduction to backend development with Go.

## ✨ Features

* Addition
* Subtraction
* Multiplication
* Division
* JSON-based responses
* Lightweight and fast API

## 🛠️ Tech Stack

* Go (Golang)
* Gin Web Framework
* REST API

## 🚀 Installation

Clone the repository:

```bash
git clone https://github.com/lysonmnk/Calculator-Gin.git
cd Calculator-Gin
```

Install dependencies:

```bash
go mod tidy
```

Run the application:

```bash
go run main.go
```

The server will start on:

```text
http://localhost:8080
```

## 📖 Usage

Send HTTP requests to the available endpoints with two numbers as parameters.

### Addition

```http
GET /add?a=10&b=5
```

Response:

```json
{
  "result": 15
}
```

### Subtraction

```http
GET /subtract?a=10&b=5
```

Response:

```json
{
  "result": 5
}
```

### Multiplication

```http
GET /multiply?a=10&b=5
```

Response:

```json
{
  "result": 50
}
```

### Division

```http
GET /divide?a=10&b=5
```

Response:

```json
{
  "result": 2
}
```

## 📂 Project Structure

```text
Calculator-Gin/
├── main.go
├── go.mod
├── go.sum
├── controllers/
├── routes/
└── README.md
```

## 🎯 Learning Objectives

This project was built to practice:

* Backend development with Go
* Building RESTful APIs
* Using the Gin Framework
* Route handling and JSON responses
* Clean project organization

## 👨‍💻 Author

**Lyson Paulus Esar Manik**

GitHub: https://github.com/lysonmnk

---

⭐ If you find this project useful, consider giving it a star.
