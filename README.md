# Password Authentication System in Go

A beginner-friendly Go API demonstrating secure password handling with `bcrypt`.

## 1. Run PostgreSQL using Docker

Start a clean Postgres container on port 5432:
```bash
docker run --name my-postgres -e POSTGRES_PASSWORD=mypassword123 -p 5432:5432 -d postgres
```

## 2. Run the Go server

First, make sure to download the dependencies:
```bash
go mod tidy
```

Then, run the server:
```bash
go run main.go db.go handlers.go
```
(Or simply `go run .` if you are in the project root)

## 3. Test using curl (or Postman)

### Register User
```bash
curl -X POST http://localhost:8080/register \
     -H "Content-Type: application/json" \
     -d '{"username": "ap7", "password": "mypassword123"}'
```
*Expected Response:* `User registered successfully`

### Login Success
```bash
curl -X POST http://localhost:8080/login \
     -H "Content-Type: application/json" \
     -d '{"username": "ap7", "password": "mypassword123"}'
```
*Expected Response:* `Login successful`

### Login Failure (Wrong Password)
```bash
curl -X POST http://localhost:8080/login \
     -H "Content-Type: application/json" \
     -d '{"username": "ap7", "password": "wrongpassword"}'
```
*Expected Response:* `Invalid credentials`
