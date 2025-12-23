package parser

import (
	"ApiGen/internal/config"
	"fmt"
	"github.com/BurntSushi/toml"
	"strconv"
	"strings"
)

func ParseTomlConfig(data []byte, apiConfig *config.Api) error {
	tomlConfig := config.Toml{}
	if err := toml.Unmarshal(data, &tomlConfig); err != nil {
		return fmt.Errorf("failed to parse TOML: %w", err)
	}

	// Config
	apiConfig.Name = tomlConfig.Name
	apiConfig.Version = tomlConfig.Version
	apiConfig.BasePath = tomlConfig.BasePath
	apiConfig.Middlewares = tomlConfig.Middlewares
	apiConfig.Types = make(map[string]config.TypeDef)
	apiConfig.Models = make(map[string]config.TypeDef)

	// Types
	for typeName, typeDef := range tomlConfig.Types {
		apiConfig.Types[typeName] = parseTypeDef(typeDef)
	}

	// Models
	for typeName, typeDef := range tomlConfig.Models {
		apiConfig.Models[typeName] = parseTypeDef(typeDef)
	}

	// Groups
	for groupName, group := range tomlConfig.Groups {
		routeGroup := config.RouteGroup{
			Name:        groupName,
			Prefix:      group.Prefix,
			Middlewares: group.Middlewares,
			Routes:      make([]config.Route, 0),
		}

		// Routes
		for _, routeStr := range group.Routes {
			route, err := parseRoute(routeStr)
			if err != nil {
				return fmt.Errorf("error parsing route '%s' in group '%s': %w", routeStr, groupName, err)
			}
			routeGroup.Routes = append(routeGroup.Routes, route)
		}

		apiConfig.Groups = append(apiConfig.Groups, routeGroup)
	}

	return nil
}

// Type example: "id:int,name:string,email:string"
func parseTypeDef(typeDef string) config.TypeDef {
	result := make(config.TypeDef)
	fields := strings.Split(typeDef, ",")

	for _, field := range fields {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}

		parts := strings.Split(field, ":")
		if len(parts) == 2 {
			fieldName := strings.TrimSpace(parts[0])
			fieldType := strings.TrimSpace(parts[1])
			result[fieldName] = fieldType
		}
	}

	return result
}

// Route example: "GET /:id -> GetUser | params:{id:int,name:string} | query:{platform:string,filter:string} | 200:User,404:Error"
func parseRoute(routeStr string) (config.Route, error) {
	route := config.Route{
		Params:   make(map[string]string),
		Query:    make(map[string]config.QueryParam),
		Response: make(map[string]config.ResponseSchema),
	}

	parts := strings.Split(routeStr, " | ")
	if len(parts) < 2 {
		return route, fmt.Errorf("invalid route format: %s", routeStr)
	}

	// Split method / path / handler
	methodPathHandler := strings.TrimSpace(parts[0])
	methodPathParts := strings.Split(methodPathHandler, " -> ")
	if len(methodPathParts) != 2 {
		return route, fmt.Errorf("invalid method/path/handler format: %s", methodPathHandler)
	}
	methodPath := strings.TrimSpace(methodPathParts[0])
	methodPathSplit := strings.Fields(methodPath)
	if len(methodPathSplit) != 2 {
		return route, fmt.Errorf("invalid method/path format: %s", methodPath)
	}
	route.Method = strings.ToUpper(methodPathSplit[0])
	path := methodPathSplit[1]

	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	if path == "/" {
		route.Path = ""
	} else {
		route.Path = path
	}
	route.Handler = strings.TrimSpace(methodPathParts[1])

	// body / params / query / responses
	for i := 1; i < len(parts); i++ {
		part := strings.TrimSpace(parts[i])
		switch {
		case strings.HasPrefix(part, "body:"):
			route.Body = strings.TrimSpace(strings.TrimPrefix(part, "body:"))

		case strings.HasPrefix(part, "params:"):
			paramStr := strings.TrimSpace(strings.TrimPrefix(part, "params:"))
			route.Params = parseKeyValuePairs(paramStr)

		case strings.HasPrefix(part, "query:"):
			queryStr := strings.TrimSpace(strings.TrimPrefix(part, "query:"))
			route.Query = parseQueryParams(queryStr)

		case isResponseSection(part):
			respMap := parseResponses(part)
			for code, schema := range respMap {
				route.Response[code] = schema
			}
		default:
			return route, fmt.Errorf("unrecognized route part: %s", part)
		}
	}

	return route, nil
}

// Query params example: query:{platform:string,filter?:string}
func parseQueryParams(str string) map[string]config.QueryParam {
	result := make(map[string]config.QueryParam)
	str = strings.Trim(str, "{}")

	pairs := strings.Split(str, ",")
	for _, pair := range pairs {
		kv := strings.Split(strings.TrimSpace(pair), ":")
		if len(kv) == 2 {
			key := strings.TrimSpace(kv[0])
			optional := strings.HasSuffix(key, "?")
			if optional {
				key = strings.TrimSuffix(key, "?")
			}
			result[key] = config.QueryParam{
				Type:     strings.TrimSpace(kv[1]),
				Optional: optional,
			}
		}
	}

	return result
}

// Response example: 200:User,404:Error
func parseResponses(str string) map[string]config.ResponseSchema {
	result := make(map[string]config.ResponseSchema)
	responses := strings.Split(str, ",")
	for _, resp := range responses {
		kv := strings.Split(strings.TrimSpace(resp), ":")
		if len(kv) == 2 {
			code := strings.TrimSpace(kv[0])
			typeName := strings.TrimSpace(kv[1])

			isArray := false
			if strings.HasSuffix(typeName, "[]") {
				isArray = true
				typeName = strings.TrimSuffix(typeName, "[]")
			}

			schema := config.ResponseSchema{
				Type:        typeName,
				Description: fmt.Sprintf("Response %s", code),
			}

			if isArray {
				schema.IsArray = true
			}
			result[code] = schema
		}
	}
	return result
}

func isResponseSection(str string) bool {
	pairs := strings.Split(str, ",")
	for _, p := range pairs {
		kv := strings.Split(strings.TrimSpace(p), ":")
		if len(kv) != 2 {
			return false
		}
		if _, err := strconv.Atoi(strings.TrimSpace(kv[0])); err != nil {
			return false
		}
	}
	return true
}

func parseKeyValuePairs(str string) map[string]string {
	result := make(map[string]string)
	str = strings.Trim(str, "{}")

	pairs := strings.Split(str, ",")
	for _, pair := range pairs {
		kv := strings.Split(strings.TrimSpace(pair), ":")
		if len(kv) == 2 {
			result[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
		}
	}

	return result
}
