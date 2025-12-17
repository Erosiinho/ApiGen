package generator

import (
	"ApiGen/internal/data"
	"fmt"
	"strings"
)

func (g *ProjectGenerator) generateReadme() string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("# %s\n\n", g.ApiConfig.Name))
	builder.WriteString(fmt.Sprintf("Version: %s\n\n", g.ApiConfig.Version))
	builder.WriteString("API automatically generated with the Go+Echo CLI generator.\n\n")

	builder.WriteString("## Installation\n\n")
	builder.WriteString("```bash\n")
	builder.WriteString("# Install dependencies\n")
	builder.WriteString("go mod tidy\n\n")
	builder.WriteString("# Copy the environment file\n")
	builder.WriteString("cp .env.example .env\n\n")
	builder.WriteString("# Start the server\n")
	builder.WriteString("go run main.go\n")
	builder.WriteString("```\n\n")

	builder.WriteString("## Project Structure\n\n")
	builder.WriteString("```\n")
	builder.WriteString(".\n")
	builder.WriteString("├── main.go                    # Entry point\n")
	builder.WriteString("├── internal/\n")
	builder.WriteString("│   ├── config/               # Configuration\n")
	builder.WriteString("│   ├── models/               # Types and structures\n")
	builder.WriteString("│   ├── handlers/             # Route handlers\n")
	builder.WriteString("│   ├── middleware/           # Custom middlewares\n")
	builder.WriteString("│   └── routes/               # Route configuration\n")
	builder.WriteString("├── .env.example              # Environment variables\n")
	builder.WriteString("└── README.md\n")
	builder.WriteString("```\n\n")

	builder.WriteString("## API Endpoints\n\n")

	for _, group := range g.ApiConfig.Groups {
		builder.WriteString(fmt.Sprintf("### %s\n\n", strings.Title(group.Name)))
		for _, route := range group.Routes {
			builder.WriteString(fmt.Sprintf("- `%s %s%s` - %s\n",
				strings.ToUpper(route.Method),
				group.Prefix,
				route.Path,
				route.Description))
		}
		builder.WriteString("\n")
	}

	builder.WriteString("## Environment Variables\n\n")
	builder.WriteString("| Variable | Description | Default |\n")
	builder.WriteString("|----------|-------------|--------|\n")
	builder.WriteString("| PORT | Server port | 8080 |\n\n")

	builder.WriteString("## Development\n\n")
	builder.WriteString("Handlers are generated with TODO comments. ")
	builder.WriteString("Implement your business logic in the handlers files.\n\n")

	return builder.String()
}

func (g *ProjectGenerator) generateEnvExample() string {
	return data.Env
}
