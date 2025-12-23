package templates

const Gorm = `package config

import (
	"%[1]s/internal/repositories"
	gormRepo "%[1]s/internal/repositories/gorm"
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type GormConnector struct {
	DB *gorm.DB
}

func NewGormConnector() *GormConnector {
	return &GormConnector{}
}

func (gc *GormConnector) Connect(dsn string) error {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect to DB using GORM: %%w", err)
	}

	gc.DB = db
	fmt.Println("Database connected!")
	return nil
}

func (gc *GormConnector) AutoMigrate(models ...interface{}) error {
	if gc.DB == nil {
		return fmt.Errorf("GORM instance is nil, call Connect() first")
	}

	err := gc.DB.AutoMigrate(models...)
	if err != nil {
		return fmt.Errorf("failed to migrate with GORM: %%w", err)
	}

	fmt.Println("Database migrated!")
	return nil
}

func (gc *GormConnector) GetInstance() interface{} {
	return gc.DB
}

func (gc *GormConnector) InitRepositories() *repositories.RepositoryManager {
	return repositories.NewRepositoryManager(
		%s
	)
}`
