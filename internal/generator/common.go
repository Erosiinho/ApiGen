package generator

import (
	"ApiGen/internal/config"
	"ApiGen/internal/data"
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

type ProjectGenerator struct {
	ApiConfig  *config.Api
	MainConfig *config.Main
}

func NewProjectGenerator(apiConfig *config.Api) *ProjectGenerator {
	return &ProjectGenerator{ApiConfig: apiConfig}
}

func (g *ProjectGenerator) Generate(outputPath string) error {
	err := os.MkdirAll("output", os.ModePerm)
	if err != nil {
		return err
	}
	zipFile, err := os.Create("output/" + outputPath)
	if err != nil {
		return fmt.Errorf("failed to create zip file: %w", err)
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	projectName := strings.ToLower(g.ApiConfig.Name)

	packageManager := config.NewPackageManager()
	mainConfig := config.NewMainConfig(projectName, g.ApiConfig.Middlewares, packageManager)
	g.MainConfig = mainConfig
	files := map[string]string{
		"go.mod":                              g.generateGoMod(),
		"main.go":                             g.generateMain(),
		"internal/config/config.go":           g.generateConfig(),
		"internal/types/types.go":             g.generateTypes(),
		"internal/types/models.go":            g.generateModels(),
		"internal/handlers/handlers.go":       g.generateHandlers(),
		"internal/middlewares/middlewares.go": g.generateMiddleware(),
		"internal/routes/routes.go":           g.generateRoutes(),
		"README.md":                           g.generateReadme(),
		".env.example":                        g.generateEnvExample(),
	}

	for filePath, content := range files {
		fullPath := filepath.Join(g.ApiConfig.Name, filePath)
		if err := g.addFileToZip(zipWriter, fullPath, content); err != nil {
			return fmt.Errorf("failed to add file %s: %w", filePath, err)
		}
	}

	return nil
}

func (g *ProjectGenerator) addFileToZip(zipWriter *zip.Writer, filename, content string) error {
	dir := filepath.Dir(filename)
	if dir != "." && dir != filename {
		dirHeader := &zip.FileHeader{
			Name: dir + "/",
		}
		dirHeader.SetMode(0755)
		if _, err := zipWriter.CreateHeader(dirHeader); err != nil {
			return err
		}
	}

	fileWriter, err := zipWriter.Create(filename)
	if err != nil {
		return err
	}

	_, err = fileWriter.Write([]byte(content))
	return err
}

func (g *ProjectGenerator) executeTemplate(tmpl string, data interface{}) (string, error) {
	t, err := template.New("template").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func (g *ProjectGenerator) generateGoMod() string {
	return fmt.Sprintf(`module %s

go %s
`, strings.ToLower(g.ApiConfig.Name), g.MainConfig.GoVersion)
}

func (g *ProjectGenerator) generateMain() string {
	swaggerAnnotations := g.generateSwaggerGlobalAnnotations()

	result, _ := g.executeTemplate(data.Main, g.MainConfig)

	return swaggerAnnotations + result
}

func (g *ProjectGenerator) generateSwaggerGlobalAnnotations() string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("// Package main %s\n", g.ApiConfig.Name))
	builder.WriteString("//\n")
	builder.WriteString(fmt.Sprintf("// @title %s API\n", g.ApiConfig.Name))
	builder.WriteString(fmt.Sprintf("// @version %s\n", g.ApiConfig.Version))
	builder.WriteString(fmt.Sprintf("// @description This is the %s API server.\n", g.ApiConfig.Name))
	builder.WriteString("// @host localhost:8080\n")
	builder.WriteString(fmt.Sprintf("// @BasePath %s\n", g.ApiConfig.BasePath))
	builder.WriteString("//\n")
	builder.WriteString("// @securityDefinitions.apikey ApiKeyAuth\n")
	builder.WriteString("// @in header\n")
	builder.WriteString("// @name Authorization\n")
	builder.WriteString("\n")

	return builder.String()
}
