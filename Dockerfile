FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o api cmd/api/main.go
RUN go build -o index-cli cmd/index-cli/main.go
RUN go build -o ask-cli cmd/ask-cli/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/api .
COPY --from=builder /app/index-cli .
COPY --from=builder /app/ask-cli .
COPY --from=builder /app/migrations ./migrations



EXPOSE 8080

CMD ["./api"]
