package generator

import (
	"ApiGen/internal/config"
	"fmt"
	"strings"
)

func (g *ProjectGenerator) generateHandlers() string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf(`package handlers
import (
	"%s"
	"%s"
	"%s"
`, g.MainConfig.Packages.Strconv, g.MainConfig.Packages.Http, g.MainConfig.Packages.Echo))

	if len(g.ApiConfig.Types) > 0 {
		projectName := strings.ToLower(g.ApiConfig.Name)
		builder.WriteString(fmt.Sprintf("\t\"%s/internal/models\"\n", projectName))
	}

	builder.WriteString(")\n\n")

	for _, group := range g.ApiConfig.Groups {
		for _, route := range group.Routes {
			builder.WriteString(g.generateHandler(route))
		}
	}

	return builder.String()
}

func (g *ProjectGenerator) generateHandler(route config.Route) string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("// %s %s\n", route.Handler, route.Description))
	builder.WriteString(fmt.Sprintf("func %s(c echo.Context) error {\n", route.Handler))

	if len(route.Params) > 0 {
		for paramName, paramType := range route.Params {
			switch paramType {
			case "int":
				builder.WriteString(fmt.Sprintf("\t%s, err := strconv.Atoi(c.Param(\"%s\"))\n", paramName, paramName))
				builder.WriteString("\tif err != nil {\n")
				builder.WriteString("\t\treturn c.JSON(http.StatusBadRequest, map[string]string{\"error\": \"Invalid parameter\"})\n")
				builder.WriteString("\t}\n")
			default:
				builder.WriteString(fmt.Sprintf("\t%s := c.Param(\"%s\")\n", paramName, paramName))
			}
		}
		builder.WriteString("\n")
	}

	if len(route.Query) > 0 {
		for queryName, queryParam := range route.Query {
			if queryParam.Optional {
				builder.WriteString(fmt.Sprintf("\t%s := c.QueryParam(\"%s\")\n", queryName, queryName))
			} else {
				builder.WriteString(fmt.Sprintf("\t%s := c.QueryParam(\"%s\")\n", queryName, queryName))
				builder.WriteString(fmt.Sprintf("\tif %s == \"\" {\n", queryName))
				builder.WriteString("\t\treturn c.JSON(http.StatusBadRequest, map[string]string{\"error\": \"Missing required query parameter\"})\n")
				builder.WriteString("\t}\n")
			}
		}
		builder.WriteString("\n")
	}

	if route.Body != "" {
		builder.WriteString(fmt.Sprintf("\tvar req models.%s\n", route.Body))
		builder.WriteString("\tif err := c.Bind(&req); err != nil {\n")
		builder.WriteString("\t\treturn c.JSON(http.StatusBadRequest, map[string]string{\"error\": \"Invalid request body\"})\n")
		builder.WriteString("\t}\n\n")
	}
	builder.WriteString("\t// TODO: Implement business logic here\n\n")

	if len(route.Response) > 0 {
		for statusCode, response := range route.Response {
			if statusCode == "200" || statusCode == "201" {
				if response.Type != "" && response.Type != "Error" {
					builder.WriteString(fmt.Sprintf("\t// Example response\n"))
					builder.WriteString(fmt.Sprintf("\tresponse := &models.%s{}\n", response.Type))
					builder.WriteString(fmt.Sprintf("\treturn c.JSON(http.Status%s, response)\n", g.getHTTPStatusName(statusCode)))
				} else {
					builder.WriteString(fmt.Sprintf("\treturn c.JSON(http.Status%s, map[string]string{\"message\": \"Success\"})\n", g.getHTTPStatusName(statusCode)))
				}
				break
			}
		}
	} else {
		builder.WriteString("\treturn c.JSON(http.StatusOK, map[string]string{\"message\": \"Success\"})\n")
	}

	builder.WriteString("}\n\n")
	return builder.String()
}
