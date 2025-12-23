package config

type Main struct {
	ProjectName string
	GoVersion   string
	Middlewares []string
	Packages    *PackageManager
}

type Api struct {
	Name        string             `json:"name"`
	Version     string             `json:"version"`
	BasePath    string             `json:"basePath"`
	Middlewares []string           `json:"middlewares"`
	Groups      []RouteGroup       `json:"groups"`
	Types       map[string]TypeDef `json:"types"`
	Models      map[string]TypeDef `json:"models"`
}

type Toml struct {
	Name        string   `toml:"name"`
	Version     string   `toml:"version"`
	BasePath    string   `toml:"basePath"`
	Middlewares []string `toml:"middlewares"`
	Groups      map[string]struct {
		Prefix      string   `toml:"prefix"`
		Middlewares []string `toml:"middlewares"`
		Routes      []string `toml:"routes"`
	} `toml:"groups"`
	Types  map[string]string `toml:"types"`
	Models map[string]string `toml:"models"`
}

type PackageManager struct {
	Os             string
	Http           string
	Log            string
	Strconv        string
	Echo           string
	EchoMiddleware string
	Dotenv         string
	Swagger        string
	Fmt            string
}

type RouteGroup struct {
	Name        string   `json:"name"`
	Prefix      string   `json:"prefix"`
	Middlewares []string `json:"middlewares"`
	Routes      []Route  `json:"routes"`
}

type Route struct {
	Method      string                    `json:"method"`
	Path        string                    `json:"path"`
	Handler     string                    `json:"handler"`
	Description string                    `json:"description"`
	Params      map[string]string         `json:"params"`
	Query       map[string]QueryParam     `json:"query"`
	Headers     map[string]string         `json:"headers"`
	Body        string                    `json:"body"`
	Response    map[string]ResponseSchema `json:"response"`
}
type QueryParam struct {
	Type     string `json:"type"`
	Optional bool   `json:"optional"`
}

type ResponseSchema struct {
	Type        string `json:"type"`
	Description string `json:"description"`
	IsArray     bool   `json:"isArray"`
}

type TypeDef map[string]string
