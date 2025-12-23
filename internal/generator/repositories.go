package generator

import (
	"ApiGen/internal/config"
	"fmt"
	"strings"
)

func (g *ProjectGenerator) generateRepositoryManager() string {
	var fields strings.Builder
	var params strings.Builder
	var assigns strings.Builder

	for i, group := range g.ApiConfig.Groups {
		name := ToPascalSingular(group.Name)

		fields.WriteString(fmt.Sprintf(
			"\t%sRepo I%s\n",
			name,
			name,
		))

		params.WriteString(fmt.Sprintf(
			"%sRepo I%s",
			strings.ToLower(name),
			name,
		))

		assigns.WriteString(fmt.Sprintf(
			"\t\t%sRepo: %sRepo,\n",
			name,
			strings.ToLower(name),
		))

		if i < len(g.ApiConfig.Groups)-1 {
			params.WriteString(", ")
		}
	}

	code := fmt.Sprintf(`package repositories

	type RepositoryManager struct {
	%s}
	
	func NewRepositoryManager(%s) *RepositoryManager {
		return &RepositoryManager{
	%s	}
	}
`,
		fields.String(),
		params.String(),
		assigns.String(),
	)

	return formatGo(code)
}

func (g *ProjectGenerator) generateRepositoryInterfaces() string {
	var b strings.Builder

	b.WriteString("package repositories\n")

	for _, group := range g.ApiConfig.Groups {
		name := ToPascalSingular(group.Name)

		b.WriteString(fmt.Sprintf(
			"type I%s interface {\n}\n\n",
			name,
		))
	}

	return formatGo(b.String())
}

func (g *ProjectGenerator) generateGormRepository(group config.RouteGroup) string {
	name := ToPascalSingular(group.Name)

	code := fmt.Sprintf(`package gorm

	import (
		"gorm.io/gorm"
	)
	
	type %sRepository struct {
		db *gorm.DB
	}
	
	func New%sRepository(db *gorm.DB) *%sRepository {
		return &%sRepository{db: db}
	}
	`,
		name,
		name,
		name,
		name,
	)

	return formatGo(code)
}

func (g *ProjectGenerator) generateGormRepositories() map[string]string {
	files := make(map[string]string)

	for _, group := range g.ApiConfig.Groups {
		filename := fmt.Sprintf(
			"internal/repositories/gorm/%s.go",
			strings.ToLower(group.Name),
		)

		files[filename] = g.generateGormRepository(group)
	}

	return files
}
