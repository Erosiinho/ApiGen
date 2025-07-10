package generator

import (
	"ApiGen/internal/data"
	"fmt"
	"strings"
)

func (g *ProjectGenerator) generateConfig() string {
	return fmt.Sprintf(data.Config, g.MainConfig.Packages.Os, g.ApiConfig.BasePath, g.ApiConfig.Version)
}

func (g *ProjectGenerator) generateTypes() string {
	var builder strings.Builder
	builder.WriteString("package models\n\n")

	for typeName, typeDef := range g.ApiConfig.Types {
		builder.WriteString(fmt.Sprintf("type %s struct {\n", typeName))
		for fieldName, fieldType := range typeDef {
			goType := g.convertJSONTypeToGo(fieldType)
			goFieldName := strings.Title(fieldName)
			jsonTag := fmt.Sprintf("`json:\"%s\"`", fieldName)
			builder.WriteString(fmt.Sprintf("\t%s %s %s\n", goFieldName, goType, jsonTag))
		}
		builder.WriteString("}\n\n")
	}

	return builder.String()
}

func (g *ProjectGenerator) generateModels() string {
	var builder strings.Builder
	builder.WriteString("package models\n\n")

	for typeName, typeDef := range g.ApiConfig.Models {
		builder.WriteString(fmt.Sprintf("type %s struct {\n", typeName))
		for fieldName, fieldType := range typeDef {
			goType := g.convertJSONTypeToGo(fieldType)
			goFieldName := strings.Title(fieldName)
			jsonTag := fmt.Sprintf("`json:\"%s\"`", fieldName)
			builder.WriteString(fmt.Sprintf("\t%s %s %s\n", goFieldName, goType, jsonTag))
		}
		builder.WriteString("}\n\n")
	}

	return builder.String()
}
