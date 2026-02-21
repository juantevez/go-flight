# ETAPA 1: Compilación
FROM golang:1.24-alpine AS builder

# Instalamos dependencias necesarias para compilar (si las hubiera)
RUN apk add --no-cache git

WORKDIR /app

# Copiamos archivos de dependencias
COPY go.mod ./
# Si tuvieras go.sum: COPY go.sum ./
RUN go mod download

# Copiamos el código fuente
COPY . .

# Compilamos el binario de forma estática (sin dependencias de C)
RUN CGO_ENABLED=0 GOOS=linux go build -o aggregator ./cmd/api/main.go

# ETAPA 2: Ejecución (Imagen final ligera)
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copiamos solo el binario desde la etapa anterior
COPY --from=builder /app/aggregator .

# Exponemos el puerto
EXPOSE 8080

# Comando para arrancar
CMD ["./aggregator"]
