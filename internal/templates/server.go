package templates

const Server = `package config

import (
	"%[1]s/internal/http/controllers"
	"%[1]s/internal/http/routes"
	"%[1]s/internal/repositories"
	"%[1]s/internal/services"
	"%[1]s/docs"
	"%[2]s"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type Config struct {
	Db *DbConfig
}

func NewConfig() *Config {
	return &Config{
		Db: NewDbConfig(),
	}
}

func (cfg *Config) Load() error {
	// load env variables
	_ = godotenv.Load()

	// set db config
	cfg.Db.Load()

	return nil
}

func (cfg *Config) InitServer(repositoryManager *repositories.RepositoryManager) (*echo.Echo, error) {
	// create http infra
	%s

	// echo
	e := echo.New()

	// middlewares
	%s

	// api routes
	%s

	return e, nil
}
`
