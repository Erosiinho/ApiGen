package generator

import (
	"ApiGen/internal/config"
	"fmt"
	"strings"
)

func (g *ProjectGenerator) generateRouters() map[string]string {
	files := make(map[string]string)

	for _, group := range g.ApiConfig.Groups {
		filename := fmt.Sprintf(
			"internal/http/routes/%s.go",
			strings.ToLower(group.Name),
		)

		files[filename] = g.generateRouter(group)
	}

	return files
}

func (g *ProjectGenerator) generateRouter(group config.RouteGroup) string {
	var b strings.Builder

	name := ToPascalSingular(group.Name)
	routerName := name + "Router"
	controllerName := name + "Controller"

	// package + imports
	b.WriteString(fmt.Sprintf(`package routes

	import (
		"%s/internal/http/controllers"
		"%s"
	`, g.MainConfig.ProjectName, g.MainConfig.Packages.Echo))

	if len(group.Middlewares) > 0 {
		b.WriteString(fmt.Sprintf(`"%s/internal/http/middlewares"`, g.MainConfig.ProjectName))
	}
	b.WriteString(")\n")

	// struct
	b.WriteString(fmt.Sprintf(`type %s struct {
	controller *controllers.%s
	}
	`, routerName, controllerName))

	// constructor
	b.WriteString(fmt.Sprintf(`func New%s(controller *controllers.%s) *%s {
		return &%s{controller: controller}
	}
	`, routerName, controllerName, routerName, routerName))

	// RegisterRoutes
	b.WriteString(fmt.Sprintf(`
	func (r *%s) RegisterRoutes(e *echo.Group) {
		g := e.Group("%s")
	`,
		routerName,
		group.Prefix,
	))

	// middlewares du group
	for _, mw := range group.Middlewares {
		if mw == "logger" || mw == "recovery" {
			continue
		}
		b.WriteString(fmt.Sprintf(
			"\tg.Use(middlewares.%sMiddleware())\n",
			strings.Title(mw),
		))
	}

	b.WriteString("\n")

	// routes
	for _, route := range group.Routes {
		b.WriteString(fmt.Sprintf(
			"\tg.%s(\"%s\", r.controller.%s)\n",
			strings.ToUpper(route.Method),
			route.Path,
			route.Handler,
		))
	}

	b.WriteString("}\n")

	return formatGo(b.String())
}

func (g *ProjectGenerator) convertTypeToSwagger(goType string) string {
	switch goType {
	case "int":
		return "integer"
	case "string":
		return "string"
	case "bool":
		return "boolean"
	case "float64":
		return "number"
	default:
		return "string"
	}
}
