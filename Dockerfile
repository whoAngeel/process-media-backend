# Etapa 1: build
FROM golang:1.23-alpine as builder

RUN apk add --no-cache git 

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# compilar el binario
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/server

# etapa 2: runtime
FROM alpine:latest

# instalar certificados ssl necesarios para https
RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/main .

COPY --from=builder /app/storage ./storage

EXPOSE 4000

CMD ["./main"]
