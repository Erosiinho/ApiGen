package generator

import (
	"ApiGen/internal/config"
	"fmt"
	"strings"
)

func (g *ProjectGenerator) generateServices() map[string]string {
	files := make(map[string]string)

	for _, group := range g.ApiConfig.Groups {
		filename := fmt.Sprintf(
			"internal/services/%s.go",
			strings.ToLower(group.Name),
		)

		files[filename] = formatGo(g.generateService(group))
	}

	return files
}

func (g *ProjectGenerator) generateService(group config.RouteGroup) string {
	var b strings.Builder

	name := ToPascalSingular(group.Name)
	serviceName := name + "Service"
	repoInterface := "I" + name

	b.WriteString(fmt.Sprintf(`package services

	import (
		"%s/internal/repositories"
	)
	
	type %s struct {
		repo repositories.%s
	}
	
	func New%s(repo repositories.%s) *%s {
		return &%s{repo: repo}
	}
	`,
		g.MainConfig.ProjectName,
		serviceName,
		repoInterface,
		serviceName,
		repoInterface,
		serviceName,
		serviceName,
	))

	return formatGo(b.String())
}
