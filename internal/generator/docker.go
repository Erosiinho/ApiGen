package generator

import "strings"

func (g *ProjectGenerator) generateDockerCompose() string {
	var builder strings.Builder

	builder.WriteString("services:\n")
	builder.WriteString("  api:\n")
	builder.WriteString("    build:\n")
	builder.WriteString("      context: .\n")
	builder.WriteString("    restart: unless-stopped\n")
	builder.WriteString("    ports:\n")
	builder.WriteString("      - \"8080:8080\"\n")
	builder.WriteString("    env_file:\n")
	builder.WriteString("      - .env\n")

	builder.WriteString("    depends_on:\n")
	builder.WriteString("      - db\n\n")

	builder.WriteString("  db:\n")
	builder.WriteString("    image: postgres:16-alpine\n")
	builder.WriteString("    restart: unless-stopped\n")
	builder.WriteString("    environment:\n")
	builder.WriteString("      POSTGRES_USER: admin\n")
	builder.WriteString("      POSTGRES_PASSWORD: admin\n")
	builder.WriteString("      POSTGRES_DB: db\n")
	builder.WriteString("    ports:\n")
	builder.WriteString("      - \"5432:5432\"\n")
	builder.WriteString("    volumes:\n")
	builder.WriteString("      - postgres_data:/var/lib/postgresql/data\n")

	builder.WriteString("volumes:\n")
	builder.WriteString("  postgres_data:\n")

	return builder.String()
}

func (g *ProjectGenerator) generateDockerfile() string {
	var b strings.Builder

	b.WriteString(`FROM golang:1.24-alpine AS builder
WORKDIR /app

COPY . .
RUN go mod tidy && go build -o server cmd/main.go
RUN go install github.com/swaggo/swag/cmd/swag@latest && swag init --dir cmd,internal,pkg --output ./docs

FROM alpine:latest
WORKDIR /app

COPY --from=builder /app/server .
COPY --from=builder /app/docs ./docs

RUN chmod +x ./server

EXPOSE 8080
CMD ["./server"]

`)

	return b.String()
}
