# Multi-stage build for production

# Stage 1: Build frontend
FROM node:20-alpine AS frontend-builder

WORKDIR /app

# Copy package files
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./

# Install pnpm
RUN npm install -g pnpm

# Install dependencies
RUN pnpm install --frozen-lockfile

# Copy source
COPY . .

# Build frontend
RUN pnpm build

# Stage 2: Build backend
FROM golang:1.23-alpine AS backend-builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY server/go.mod server/go.sum ./

# Download dependencies
RUN go mod download

# Copy server source
COPY server/ .

# Copy frontend dist from previous stage
COPY --from=frontend-builder /app/dist ./static/dist

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o bin/server ./cmd/server/main.go

# Stage 3: Runtime
FROM alpine:3.19

WORKDIR /app

# Install ca-certificates
RUN apk add --no-cache ca-certificates

# Copy binary and static files
COPY --from=backend-builder /app/bin/server /app/server
COPY --from=backend-builder /app/static /app/static

# Create data directory
RUN mkdir -p /app/data

# Expose port
EXPOSE 8080

# Run server
CMD ["/app/server"]
