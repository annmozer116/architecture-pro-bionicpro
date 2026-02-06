FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bionicpro-auth ./cmd/bionicpro-auth

FROM alpine:latest
WORKDIR /root
COPY --from=builder /app/bionicpro-auth .
CMD ["./bionicpro-auth"]


