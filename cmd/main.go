// main.go
package main

import (
	"ApiGen/internal/config"
	"ApiGen/internal/generator"
	"ApiGen/internal/parser"
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	var configFile = flag.String("config", "", "Path to the configuration file (TOML)")
	var output = flag.String("output", "", "Output zip file path (default: {project-name}.zip)")
	flag.Parse()

	if *configFile == "" {
		fmt.Println("Usage: ./apiGen -config <config.toml> -output <output.zip>")
		os.Exit(1)
	}

	// Lire le fichier de configuration
	configData, err := os.ReadFile(*configFile)
	if err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}

	var apiConfig config.Api

	err = parser.ParseTomlConfig(configData, &apiConfig)
	if err != nil {
		log.Fatalf("Error parsing config TOML: %v", err)
	}

	// Déterminer le nom du fichier de sortie
	outputFile := *output
	if outputFile == "" {
		outputFile = fmt.Sprintf("%s.zip", apiConfig.Name)
	}

	// Générer le projet
	g := generator.NewProjectGenerator(&apiConfig)
	if err := g.Generate(outputFile); err != nil {
		log.Fatalf("Error generating project: %v", err)
	}

	fmt.Printf("✅ Project '%s' generated successfully as '%s'\n", apiConfig.Name, outputFile)
}
