package data

const Main = `package main

import (
	"{{.Packages.Log}}"
	"{{.Packages.Os}}"
	"{{.ProjectName}}/internal/config"
	"{{.ProjectName}}/internal/routes"
	"{{.Packages.Dotenv}}"
	"{{.Packages.Echo}}"
	"{{.Packages.EchoMiddleware}}"
)

func main() {
	// Charger les variables d'environnement
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Charger la configuration
	cfg := config.Load()

	// Créer l'instance Echo
	e := echo.New()

	// Middlewares globaux{{range .Middlewares}}
	{{if eq . "logger"}}e.Use(middleware.Logger()){{end}}
	{{if eq . "recovery"}}e.Use(middleware.Recover()){{end}}
	{{if eq . "cors"}}e.Use(middleware.CORS()){{end}}{{end}}

	// Configurer les routes
	routes.SetupRoutes(e, cfg)

	// Démarrer le serveur
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Server starting on port %s", port)
	log.Fatal(e.Start(":" + port))
}
`
