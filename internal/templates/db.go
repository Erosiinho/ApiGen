package templates

const Db = `package config

import (
	"{{.ProjectName}}/internal/repositories"
	"{{.Packages.Fmt}}"
	"{{.Packages.Os}}"
)

type DbConfig struct {
	Host      string
	Port      string
	Name      string
	Username  string
	Password  string
	Connector DBConnector
}

type DBConnector interface {
	Connect(dsn string) error
	AutoMigrate(models ...interface{}) error
	GetInstance() interface{}
	InitRepositories() *repositories.RepositoryManager
}

func NewDbConfig() *DbConfig {
	return &DbConfig{
		Host:     "localhost",
		Port:     "5432",
		Name:     "db",
		Username: "admin",
		Password: "admin",
	}
}

func (cfg *DbConfig) Initialize() (DBConnector, error) {
	if cfg.Connector == nil {
		return nil, fmt.Errorf("database connector not initialized")
	}
	err := cfg.Connector.Connect(cfg.getDSN())
	if err != nil {
		return nil, err
	}
	err = cfg.Connector.AutoMigrate()
	if err != nil {
		return nil, err
	}
	return cfg.Connector, nil
}

func (cfg *DbConfig) Load() {
	host := os.Getenv("DB_HOST")
	if host != "" {
		cfg.Host = host
	}
	port := os.Getenv("DB_PORT")
	if port != "" {
		cfg.Port = port
	}
	name := os.Getenv("DB_NAME")
	if name != "" {
		cfg.Name = name
	}
	user := os.Getenv("DB_USER")
	if user != "" {
		cfg.Username = user
	}
	password := os.Getenv("DB_PASSWORD")
	if password != "" {
		cfg.Password = password
	}
}

func (cfg *DbConfig) getDSN() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.Host, cfg.Username, cfg.Password, cfg.Name, cfg.Port,
	)
}`
