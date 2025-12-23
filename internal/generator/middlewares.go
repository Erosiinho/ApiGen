package generator

import (
	"fmt"
	"strings"
)

func (g *ProjectGenerator) generateMiddleware(name string) string {
	funcName := strings.Title(name) + "Middleware"

	return fmt.Sprintf(`package middlewares

	import (
		"%s"
	)
	
	func %s() echo.MiddlewareFunc {
		return func(next echo.HandlerFunc) echo.HandlerFunc {
			return func(c echo.Context) error {
				// TODO: implement %s middleware
				return next(c)
			}
		}
	}
	`,
		g.MainConfig.Packages.Echo,
		funcName,
		name,
	)
}

func (g *ProjectGenerator) generateCustomMiddlewares() map[string]string {
	files := make(map[string]string)

	middlewares := make(map[string]bool)
	for _, group := range g.ApiConfig.Groups {
		for _, mw := range group.Middlewares {
			middlewares[mw] = true
		}
	}

	for mw := range middlewares {
		filename := fmt.Sprintf(
			"internal/http/middlewares/%s.go",
			strings.ToLower(mw),
		)

		files[filename] = formatGo(g.generateMiddleware(mw))
	}

	return files
}
