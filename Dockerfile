# ---- Build Stage ----
FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o main ./cmd/main.go
#RUN go build -o seed ./cmd/seed/main.go

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/main .
#COPY --from=builder /app/seed .
COPY --from=builder /app/docs /root/docs

#COPY database/seeders/service_definitions.json /root/seeders/service_definitions.json

COPY .env .env

EXPOSE 8080

CMD ["./main"]
