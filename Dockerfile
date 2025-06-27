# ---- Build Stage ----
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git unzip
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod tidy

COPY . .

RUN go build -o ApiGen cmd/main.go
RUN go install github.com/swaggo/swag/cmd/swag@latest

# ---- Runtime Stage ----
FROM golang:1.24-alpine

RUN apk add --no-cache unzip bash
COPY --from=builder /go/bin/swag /usr/local/bin/swag

WORKDIR /app
COPY --from=builder /app/ApiGen .

COPY docker-build.sh .
RUN chmod +x docker-build.sh

RUN mkdir -p /app/output

EXPOSE 8080

CMD ["./docker-build.sh"]