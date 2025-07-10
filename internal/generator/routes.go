package generator

import (
	"fmt"
	"strings"
)

func (g *ProjectGenerator) generateRoutes() string {
	var builder strings.Builder
	projectName := strings.ToLower(g.ApiConfig.Name)

	builder.WriteString(fmt.Sprintf(`package routes

import (
	"%s"
	"%s"
`, g.MainConfig.Packages.Echo, g.MainConfig.Packages.Swagger))
	builder.WriteString(fmt.Sprintf("\t\"%s/internal/config\"\n", projectName))
	builder.WriteString(fmt.Sprintf("\t\"%s/internal/handlers\"\n", projectName))
	builder.WriteString(fmt.Sprintf("\t\"%s/internal/middlewares\"\n", projectName))
	builder.WriteString(fmt.Sprintf("\t_ \"%s/docs\" // Import generated docs\n", projectName))
	builder.WriteString(")\n\n")

	builder.WriteString("func SetupRoutes(e *echo.Echo, cfg *config.Config) {\n")

	builder.WriteString("\t// Swagger documentation\n")
	builder.WriteString("\te.GET(\"/swagger/*\", echoSwagger.WrapHandler)\n\n")

	builder.WriteString(fmt.Sprintf("\t// Groupe API principal avec le base path: %s\n", g.ApiConfig.BasePath))
	builder.WriteString(fmt.Sprintf("\tapi := e.Group(\"%s\")\n\n", g.ApiConfig.BasePath))

	for _, group := range g.ApiConfig.Groups {
		builder.WriteString(fmt.Sprintf("\t// Groupe %s\n", group.Name))
		builder.WriteString(fmt.Sprintf("\t%sGroup := api.Group(\"%s\")\n", group.Name, group.Prefix))

		if len(group.Middlewares) > 0 {
			for _, mw := range group.Middlewares {
				middlewareName := strings.Title(mw) + "Middleware"
				builder.WriteString(fmt.Sprintf("\t%sGroup.Use(middleware.%s())\n", group.Name, middlewareName))
			}
		}

		builder.WriteString("\n")

		for _, route := range group.Routes {
			method := strings.ToUpper(route.Method)
			builder.WriteString(fmt.Sprintf("\t// %s - %s\n", route.Handler, route.Description))
			builder.WriteString(fmt.Sprintf("\t%sGroup.%s(\"%s\", handlers.%s) // %s %s%s\n",
				group.Name,
				strings.ToUpper(method),
				route.Path,
				route.Handler,
				method,
				group.Prefix,
				route.Path))
		}
		builder.WriteString("\n")
	}

	builder.WriteString("}\n")
	return builder.String()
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

func (g *ProjectGenerator) generateMiddleware() string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf(`package middleware
import (
	"%s"
)

`, g.MainConfig.Packages.Echo))

	middlewares := make(map[string]bool)
	for _, group := range g.ApiConfig.Groups {
		for _, mw := range group.Middlewares {
			middlewares[mw] = true
		}
	}

	for middlewareName := range middlewares {
		functionName := strings.Title(middlewareName) + "Middleware"

		builder.WriteString(fmt.Sprintf("// %s - Middleware %s\n", functionName, middlewareName))
		builder.WriteString(fmt.Sprintf("func %s() echo.MiddlewareFunc {\n", functionName))
		builder.WriteString(fmt.Sprintf(`    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            // TODO: Implement %s middleware logic
            return next(c)
        }
    }`, middlewareName))
		builder.WriteString("\n}\n\n")
	}

	return builder.String()
}
