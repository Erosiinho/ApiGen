package config

func NewMainConfig(projectName string, middlewares []string, packages *PackageManager) *Main {
	return &Main{
		ProjectName: projectName,
		GoVersion:   goVersion,
		Middlewares: middlewares,
		Packages:    packages,
	}
}

func NewPackageManager() *PackageManager {
	return &PackageManager{
		Os:             osPackage,
		Http:           httpPackage,
		Echo:           echoPackage,
		EchoMiddleware: echoMiddlewarePackage,
		Strconv:        strConvPackage,
		Dotenv:         envPackage,
		Log:            logPackage,
		Swagger:        swaggerPackage,
		Fmt:            fmtPackage,
	}
}
