# Etapa 1: build
FROM golang:tip-trixie as builder

RUN apt-get update && apt-get install -y git 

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
