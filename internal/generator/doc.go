package generator

import (
	"ApiGen/internal/templates"
	"fmt"
	"strings"
)

func (g *ProjectGenerator) generateReadme() string {
	var b strings.Builder

	b.WriteString(fmt.Sprintf("# %s\n\n", g.ApiConfig.Name))
	b.WriteString(fmt.Sprintf("Version: %s\n\n", g.ApiConfig.Version))
	b.WriteString("API automatically generated with the Go + Echo CLI generator.\n\n")

	// Installation
	b.WriteString("## Installation\n\n")
	b.WriteString("```bash\n")
	b.WriteString("# Install dependencies\n")
	b.WriteString("go mod tidy\n\n")
	b.WriteString("# Copy the environment file\n")
	b.WriteString("cp .env.example .env\n\n")
	b.WriteString("# Start the server\n")
	b.WriteString("go run ./cmd/main.go\n")
	b.WriteString("```\n\n")

	// Project structure
	b.WriteString("## Project Structure\n\n")
	b.WriteString("```\n")
	b.WriteString(".\n")
	b.WriteString("├── cmd/main.go\n")
	b.WriteString("├── internal/\n")
	b.WriteString("│   ├── config/\n")
	b.WriteString("│   │   ├── server.go        # HTTP server configuration\n")
	b.WriteString("│   │   ├── db.go            # Database configuration\n")
	b.WriteString("│   │   └── gorm.go          # GORM connector and repositories\n")
	b.WriteString("│   ├── http/\n")
	b.WriteString("│   │   ├── controllers/     # HTTP controllers\n")
	b.WriteString("│   │   ├── middlewares/     # Custom middlewares\n")
	b.WriteString("│   │   └── routes/          # Route definitions\n")
	b.WriteString("│   ├── services/            # Business logic\n")
	b.WriteString("│   └── repositories/        # Data access layer\n")
	b.WriteString("├── pkg/\n")
	b.WriteString("│   └── types/               # Shared types and models\n")
	b.WriteString("├── .env.example\n")
	b.WriteString("├── README.md\n")
	b.WriteString("```\n\n")

	// API Endpoints
	b.WriteString("## API Endpoints\n\n")
	for _, group := range g.ApiConfig.Groups {
		b.WriteString(fmt.Sprintf("### %s\n\n", strings.Title(group.Name)))
		for _, route := range group.Routes {
			b.WriteString(fmt.Sprintf(
				"- `%s %s%s` – %s\n",
				strings.ToUpper(route.Method),
				group.Prefix,
				route.Path,
				route.Description,
			))
		}
		b.WriteString("\n")
	}

	// Environment variables
	b.WriteString("## Environment Variables\n\n")
	b.WriteString("| Variable | Description | Default |\n")
	b.WriteString("|----------|-------------|---------|\n")
	b.WriteString("| PORT | HTTP server port | 8080 |\n")
	b.WriteString("| DB_HOST | Database host | localhost |\n")
	b.WriteString("| DB_PORT | Database port | 5432 |\n")
	b.WriteString("| DB_NAME | Database name | myapp |\n")
	b.WriteString("| DB_USER | Database user | user |\n")
	b.WriteString("| DB_PASSWORD | Database password | password |\n\n")

	// Development notes
	b.WriteString("## Development\n\n")
	b.WriteString("Controllers and services are generated with TODO comments. ")
	b.WriteString("Implement your business logic in the service layer, ")
	b.WriteString("and keep controllers thin.\n\n")

	return b.String()
}

func (g *ProjectGenerator) generateEnvExample() string {
	return templates.Env
}
