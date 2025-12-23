package generator

import (
	"ApiGen/internal/config"
	"fmt"
	"strings"
)

func (g *ProjectGenerator) generateControllers() map[string]string {
	files := make(map[string]string)

	for _, group := range g.ApiConfig.Groups {
		filename := fmt.Sprintf(
			"internal/http/controllers/%s.go",
			strings.ToLower(group.Name),
		)

		files[filename] = formatGo(g.generateController(group))
	}

	return files
}

func (g *ProjectGenerator) generateController(group config.RouteGroup) string {
	var b strings.Builder

	controllerName := ToPascalSingular(group.Name) + "Controller"
	serviceName := ToPascalSingular(group.Name) + "Service"

	// package + imports
	b.WriteString(fmt.Sprintf(`package controllers

	import (
		"%[1]s/internal/services"
		"%[1]s/pkg/types"
		"%s"
		"%s"
	)
	`, g.MainConfig.ProjectName, g.MainConfig.Packages.Echo, g.MainConfig.Packages.Http))

	// struct
	b.WriteString(fmt.Sprintf(`type %s struct {
		service *services.%s
	}
	`, controllerName, serviceName))

	// constructor
	b.WriteString(fmt.Sprintf(`func New%s(service *services.%s) *%s {
		return &%s{
			service: service,
		}
	}
	`, controllerName, serviceName, controllerName, controllerName))

	// methods
	for _, route := range group.Routes {
		b.WriteString(g.generateControllerMethod(route, controllerName, group.Name, group.Prefix))
	}

	return b.String()
}

func (g *ProjectGenerator) generateControllerMethod(route config.Route, controllerName, groupName, groupPrefix string) string {
	var b strings.Builder

	b.WriteString(g.generateSwaggerComments(route, groupName, groupPrefix))

	b.WriteString(fmt.Sprintf(
		"func (c *%s) %s(ctx echo.Context) error {\n",
		controllerName,
		route.Handler,
	))

	// params
	for name, _ := range route.Params {
		b.WriteString(fmt.Sprintf(
			"\t%s := ctx.Param(\"%s\")\n",
			name, name,
		))
	}

	// query
	for name, q := range route.Query {
		b.WriteString(fmt.Sprintf("\t%s := ctx.QueryParam(\"%s\")\n", name, name))
		if !q.Optional {
			b.WriteString(fmt.Sprintf("\tif %s == \"\" {\n", name))
			b.WriteString("\t\treturn ctx.JSON(http.StatusBadRequest, map[string]string{\"error\": \"Missing query parameter\"})\n")
			b.WriteString("\t}\n")
		}
	}

	// body
	if route.Body != "" {
		b.WriteString(fmt.Sprintf("\tvar req types.%s\n", route.Body))
		b.WriteString("\tif err := ctx.Bind(&req); err != nil {\n")
		b.WriteString("\t\treturn ctx.JSON(http.StatusBadRequest, map[string]string{\"error\": \"Invalid body\"})\n")
		b.WriteString("\t}\n")
	}

	b.WriteString("\n\t// TODO: call service layer\n\n")

	for paramName := range route.Params {
		b.WriteString(fmt.Sprintf("\t_ = %s\n", paramName))
	}
	for queryName := range route.Query {
		b.WriteString(fmt.Sprintf("\t_ = %s\n", queryName))
	}

	if len(route.Response) > 0 {
		for statusCode, response := range route.Response {
			if statusCode == "200" || statusCode == "201" {
				if response.Type != "" && response.Type != "Error" {
					b.WriteString(fmt.Sprintf("\t// Example response\n"))
					b.WriteString(fmt.Sprintf("\tresponse := &types.%s{}\n", response.Type))
					b.WriteString(fmt.Sprintf("\treturn ctx.JSON(http.Status%s, response)\n", g.getHTTPStatusName(statusCode)))
				} else {
					b.WriteString(fmt.Sprintf("\treturn ctx.JSON(http.Status%s, map[string]string{\"message\": \"Success\"})\n", g.getHTTPStatusName(statusCode)))
				}
				break
			}
		}
	} else {
		b.WriteString("\treturn ctx.JSON(http.StatusOK, map[string]string{\"message\": \"Success\"})\n")
	}

	b.WriteString("}\n\n")

	return b.String()
}

func (g *ProjectGenerator) generateSwaggerComments(route config.Route, groupName string, groupPrefix string) string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("// %s godoc\n", route.Handler))
	builder.WriteString(fmt.Sprintf("// @Summary %s\n", route.Description))
	builder.WriteString(fmt.Sprintf("// @Description %s\n", route.Description))
	builder.WriteString(fmt.Sprintf("// @Tags %s\n", strings.Title(groupName)))

	if route.Body != "" {
		builder.WriteString("// @Accept json\n")
	}
	builder.WriteString("// @Produce json\n")

	for paramName, paramType := range route.Params {
		builder.WriteString(fmt.Sprintf("// @Param %s path %s true \"%s\"\n",
			paramName, g.convertTypeToSwagger(paramType), strings.Title(paramName)))
	}

	for queryName, query := range route.Query {
		builder.WriteString(fmt.Sprintf("// @Param %s query %s false \"%s\"\n",
			queryName, g.convertTypeToSwagger(query.Type), strings.Title(queryName)))
	}

	if route.Body != "" {
		builder.WriteString(fmt.Sprintf("// @Param request body types.%s true \"Request body\"\n", route.Body))
	}

	for key, resp := range route.Response {
		if resp.Type == "Error" {
			builder.WriteString(fmt.Sprintf("// @Failure %s {object} types.%s\n", key, resp.Type))
		} else {
			prefix := ""
			if resp.IsArray {
				prefix = "[]"
			}
			builder.WriteString(fmt.Sprintf("// @Success %s {object} %stypes.%s\n", key, prefix, resp.Type))
		}
	}

	fullPath := groupPrefix + route.Path
	builder.WriteString(fmt.Sprintf("// @Router %s [%s]\n", fullPath, strings.ToLower(route.Method)))

	return builder.String()
}
