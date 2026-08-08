## Go REST API Development

This repository demonstrates how to build REST APIs in Go using the `net/http` package and `gorilla/mux`, without using web frameworks like Gin or GORM. 

It contains two projects: 

- `project-1` is a beginner-friendly REST API with everything implemented in a single `main.go` file. It uses hardcoded product data without a database and focuses on understanding how to create routes and handle HTTP requests in Go. 

- `project-2` is a more complete REST API with MySQL database integration. It demonstrates CRUD APIs, connecting Go with MySQL using `database/sql`, handling JSON requests/responses, and writing API tests using Go's `testing` and `httptest` packages.

## Setup and Run `project-2`

### 1. Clone the repository

```bash
git clone `https://github.com/amanpandey3956/golang.git`
cd my-inventory
```

### 2. Install Go dependencies

Run: `go mod tidy`

### 3. Run the application

`go run .` 

The API will start at: `http://localhost:3000`

### API Endpoints

| Method | Endpoint        | Description      |
| ------ | --------------- | ---------------- |
| GET    | `/products`     | Get all products |
| GET    | `/product/{id}` | Get a product    |
| POST   | `/product`      | Create a product |
| PUT    | `/product/{id}` | Update a product |
| DELETE | `/product/{id}` | Delete a product |
