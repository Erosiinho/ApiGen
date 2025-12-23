package templates

const Main = `package main

import (
	"{{.ProjectName}}/internal/config"
)

func main() {
	// config
	cfg := config.NewConfig()
	err := cfg.Load()
	if err != nil {
		panic(err)
	}

	// db connector
	cfg.Db.Connector = config.NewGormConnector()
	dbConnector, err := cfg.Db.Initialize()
	if err != nil {
		panic(err)
	}

	// get db repositories manager
	repoManager := dbConnector.InitRepositories()

	// init server
	e, err := cfg.InitServer(repoManager)
	if err != nil {
		panic(err)
	}

	// start server
	e.Logger.Fatal(e.Start(":8080"))
}

`
