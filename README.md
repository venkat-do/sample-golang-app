# Sample Golang App

A simple HTTP server built with Go for benchmarking and testing purposes.

## Features

- HTTP server with JSON responses
- Health check endpoint
- Runtime metrics endpoint
- Environment-aware configuration
- Production-ready logging

## Endpoints

- `GET /` - Main endpoint with service information
- `GET /health` - Health check endpoint
- `GET /metrics` - Runtime metrics (memory, goroutines, etc.)

## Local Development

```bash
# Install dependencies (none required for this app)
go mod tidy

# Run the application
go run main.go

# Or build and run
go build -o main .
./main
```

## Environment Variables

- `PORT` - Server port (default: 8080)
- `GO_ENV` - Environment (development/production)

## Docker Support

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o main .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
CMD ["./main"]
```

## Deployment

This app is designed to work with:
- DigitalOcean App Platform
- Heroku
- Railway
- Any container platform

The app automatically detects the PORT environment variable and binds to it.
