package generator

import (
	"ApiGen/internal/templates"
	"fmt"
	"strings"
)

func (g *ProjectGenerator) generateServerConfig() string {
	return formatGo(fmt.Sprintf(
		templates.Server,
		g.MainConfig.ProjectName,
		g.MainConfig.Packages.Swagger,
		g.generateHttpInfra(),
		g.generateMiddlewares(),
		g.generateRoutes(),
	))
}

func (g *ProjectGenerator) generateGormConfig() string {
	var b strings.Builder

	for _, group := range g.ApiConfig.Groups {
		name := ToPascalSingular(group.Name)

		b.WriteString(fmt.Sprintf(
			"gormRepo.New%sRepository(gc.DB)",
			name,
		))

		b.WriteString(",\n")
	}

	return formatGo(fmt.Sprintf(
		templates.Gorm,
		g.MainConfig.ProjectName,
		b.String(),
	))
}

func (g *ProjectGenerator) generateDbConfig() string {
	result, _ := g.executeTemplate(templates.Db, g.MainConfig)
	return formatGo(result)
}

func (g *ProjectGenerator) generateHttpInfra() string {
	var b strings.Builder

	for _, group := range g.ApiConfig.Groups {
		name := ToPascalSingular(group.Name)
		lower := strings.ToLower(name)

		b.WriteString(fmt.Sprintf(
			"%sService := services.New%sService(repositoryManager.%sRepo)\n",
			lower, name, name,
		))

		b.WriteString(fmt.Sprintf(
			"%sController := controllers.New%sController(%sService)\n",
			lower, name, lower,
		))

		b.WriteString(fmt.Sprintf(
			"%sRouter := routes.New%sRouter(%sController)\n\n",
			lower, name, lower,
		))
	}

	return b.String()
}

func (g *ProjectGenerator) generateMiddlewares() string {
	var b strings.Builder

	for _, mw := range g.ApiConfig.Middlewares {
		switch mw {
		case "recovery":
			b.WriteString("e.Use(middleware.Recover())\n")
		case "logger":
			b.WriteString("e.Use(middleware.Logger())\n")
		default:
			b.WriteString(fmt.Sprintf("e.Use(%s)\n", mw))
		}
	}

	return b.String()
}

func (g *ProjectGenerator) generateRoutes() string {
	var b strings.Builder

	b.WriteString("\t// Swagger documentation\n")
	b.WriteString("\t_ = docs.SwaggerInfo.Title\n")
	b.WriteString("\te.GET(\"/swagger/*\", echoSwagger.WrapHandler)\n\n")
	b.WriteString(fmt.Sprintf(
		"apiGroup := e.Group(\"%s\")\n",
		g.ApiConfig.BasePath,
	))

	for _, group := range g.ApiConfig.Groups {
		name := ToPascalSingular(group.Name)
		lower := strings.ToLower(name)

		b.WriteString(fmt.Sprintf(
			"%sRouter.RegisterRoutes(apiGroup)\n",
			lower,
		))
	}

	return b.String()
}
