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
	builder.WriteString("API générée automatiquement avec le générateur CLI Go+Echo.\n\n")

	builder.WriteString("## Installation\n\n")
	builder.WriteString("```bash\n")
	builder.WriteString("# Installer les dépendances\n")
	builder.WriteString("go mod tidy\n\n")
	builder.WriteString("# Copier le fichier d'environnement\n")
	builder.WriteString("cp .env.example .env\n\n")
	builder.WriteString("# Lancer le serveur\n")
	builder.WriteString("go run main.go\n")
	builder.WriteString("```\n\n")

	builder.WriteString("## Structure du projet\n\n")
	builder.WriteString("```\n")
	builder.WriteString(".\n")
	builder.WriteString("├── main.go                    # Point d'entrée\n")
	builder.WriteString("├── internal/\n")
	builder.WriteString("│   ├── config/               # Configuration\n")
	builder.WriteString("│   ├── models/               # Types et structures\n")
	builder.WriteString("│   ├── handlers/             # Handlers des routes\n")
	builder.WriteString("│   ├── middleware/           # Middlewares personnalisés\n")
	builder.WriteString("│   └── routes/               # Configuration des routes\n")
	builder.WriteString("├── .env.example              # Variables d'environnement\n")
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

	builder.WriteString("## Variables d'environnement\n\n")
	builder.WriteString("| Variable | Description | Défaut |\n")
	builder.WriteString("|----------|-------------|--------|\n")
	builder.WriteString("| PORT | Port du serveur | 8080 |\n\n")

	builder.WriteString("## Développement\n\n")
	builder.WriteString("Les handlers sont générés avec des TODO comments. ")
	builder.WriteString("Implémentez votre logique métier dans les fichiers handlers.\n\n")

	return builder.String()
}

func (g *ProjectGenerator) generateEnvExample() string {
	return data.Env
}
