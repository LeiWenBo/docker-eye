# Build frontend
FROM node:20-alpine AS web_builder
WORKDIR /build
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Build Go backend
FROM golang:1.21-alpine AS server_builder
ENV GOPROXY=https://goproxy.cn,direct
WORKDIR /build
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
# Copy frontend dist into the web/ directory for go:embed
COPY --from=web_builder /build/dist ./web/
RUN CGO_ENABLED=0 GOOS=linux go build -o docker-eye main.go

# Final stage
FROM alpine:latest
RUN apk add --no-cache ca-certificates curl
WORKDIR /app
COPY --from=server_builder /build/docker-eye /app/
EXPOSE 3000
CMD ["./docker-eye"]
