package generator

import (
	"go/format"
	"strings"
)

func (g *ProjectGenerator) convertJSONTypeToGo(jsonType string) string {
	switch jsonType {
	case "string":
		return "string"
	case "int":
		return "int"
	case "bool":
		return "bool"
	case "float":
		return "float64"
	default:
		return "interface{}"
	}
}

func (g *ProjectGenerator) getHTTPStatusName(code string) string {
	statusNames := map[string]string{
		"200": "OK",
		"201": "Created",
		"400": "BadRequest",
		"401": "Unauthorized",
		"404": "NotFound",
		"500": "InternalServerError",
	}
	if name, exists := statusNames[code]; exists {
		return name
	}
	return "OK"
}

func ToPascalSingular(name string) string {
	if strings.HasSuffix(name, "s") {
		name = name[:len(name)-1]
	}
	return strings.Title(name)
}

func formatGo(code string) string {
	formatted, err := format.Source([]byte(code))
	if err != nil {
		return code
	}
	return string(formatted)
}
