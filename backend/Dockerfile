FROM golang:1.22-alpine AS builder

WORKDIR /app

# Instalar dependências necessárias para o build
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build do binário (CGO_ENABLED=0 já que estamos usando modernc.org/sqlite)
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/main .
COPY --from=builder /app/version.txt .

EXPOSE 8080

CMD ["./main"]
