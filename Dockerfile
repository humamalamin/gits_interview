# Build Stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install necessary build tools
RUN apk add --no-cache git

# Copy gomod and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/server/main.go

# Final Stage
FROM alpine:latest

WORKDIR /app

# Install bash and tzdata
RUN apk add --no-cache tzdata bash

# Copy the binary from the builder stage
COPY --from=builder /app/main .
# Assuming .env might be passed via Docker runtime or copied, 
# for best practice copy it if it exists or rely on environment variables
COPY .env* ./

EXPOSE 8080

CMD ["./main"]
