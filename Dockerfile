FROM golang:1.25.3-alpine3.22

# Instalar Air para hot reload
RUN go install github.com/air-verse/air@latest

# Instalar herramientas de desarrollo útiles
RUN apk add --no-cache git

WORKDIR /app

# Copiar archivos de módulos primero (para cache de Docker)
COPY go.mod go.sum ./
RUN go mod download

# Copiar todo el código fuente
COPY . .

# Crear directorio tmp para Air
RUN mkdir -p tmp

# Exponer el puerto
EXPOSE 4000

# Iniciar Air
CMD ["air", "-c", ".air.toml"]