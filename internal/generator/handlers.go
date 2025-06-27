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

	builder.WriteString(")\n\n" +
		"var _ = strconv.Itoa" +
		"\n\n")

	for _, group := range g.ApiConfig.Groups {
		for _, route := range group.Routes {
			builder.WriteString(g.generateHandler(route, group.Name, group.Prefix))
		}
	}

	return builder.String()
}

func (g *ProjectGenerator) generateHandler(route config.Route, groupName string, groupPrefix string) string {
	var builder strings.Builder

	swaggerComments := g.generateSwaggerComments(route, groupName, groupPrefix)
	builder.WriteString(swaggerComments)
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

	for paramName := range route.Params {
		builder.WriteString(fmt.Sprintf("\t_ = %s\n", paramName))
	}
	for queryName := range route.Query {
		builder.WriteString(fmt.Sprintf("\t_ = %s\n", queryName))
	}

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

func (g *ProjectGenerator) generateSwaggerComments(route config.Route, groupName string, groupPrefix string) string {
	var builder strings.Builder

	// Titre et description
	builder.WriteString(fmt.Sprintf("// %s godoc\n", route.Handler))
	builder.WriteString(fmt.Sprintf("// @Summary %s\n", route.Description))
	builder.WriteString(fmt.Sprintf("// @Description %s\n", route.Description))
	builder.WriteString(fmt.Sprintf("// @Tags %s\n", strings.Title(groupName)))

	// Content types
	if route.Body != "" {
		builder.WriteString("// @Accept json\n")
	}
	builder.WriteString("// @Produce json\n")

	// Paramètres
	for paramName, paramType := range route.Params {
		builder.WriteString(fmt.Sprintf("// @Param %s path %s true \"%s\"\n",
			paramName, g.convertTypeToSwagger(paramType), strings.Title(paramName)))
	}

	// Query parameters
	for queryName, query := range route.Query {
		builder.WriteString(fmt.Sprintf("// @Param %s query %s false \"%s\"\n",
			queryName, g.convertTypeToSwagger(query.Type), strings.Title(queryName)))
	}

	// Body parameter
	if route.Body != "" {
		builder.WriteString(fmt.Sprintf("// @Param request body models.%s true \"Request body\"\n", route.Body))
	}

	// Responses
	for key, resp := range route.Response {
		if resp.Type == "Error" {
			builder.WriteString(fmt.Sprintf("// @Failure %s {object} models.%s\n", key, resp.Type))
		} else {
			prefix := ""
			if resp.IsArray {
				prefix = "[]"
			}
			builder.WriteString(fmt.Sprintf("// @Success %s {object} %smodels.%s\n", key, prefix, resp.Type))
		}
	}

	// Router
	fullPath := groupPrefix + route.Path
	builder.WriteString(fmt.Sprintf("// @Router %s [%s]\n", fullPath, strings.ToLower(route.Method)))

	return builder.String()
}
