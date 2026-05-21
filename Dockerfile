FROM golang:1.26.3-alpine AS builder

WORKDIR /app

# Copy go module files first
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy all project files
COPY . .

# Build app
RUN go build -o main .

# Production image
FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/main .

EXPOSE 8080

CMD ["./main"]