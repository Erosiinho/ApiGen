# ApiGen
ApiGen is a code generator that automatically creates a complete REST API skeleton based on the Echo framework (Golang) from a simple TOML configuration file.

## 🚀 Features
- **Automatic generation** of routes, middlewares, types, responses, and documentation
- **Echo framework** integration
- **TOML-based configuration** for easy setup
- **Complete project structure** ready to use
- **Built-in documentation** generation
- **Docker support** for easy deployment and development

## 📋 Prerequisites
- Go 1.24+ (for local development)
- Docker & Docker Compose (for containerized usage)
- Basic knowledge of Go and REST APIs

## ⚙️ Configuration
Create a TOML configuration file to define your API structure. The configuration supports global settings, route groups, and type definitions.

```toml
# Global API settings
name = "MyAPI"
version = "1.0.0"
basePath = "/api/v1"
middlewares = ["logger", "recovery"]

# Route groups
[groups.users]
prefix = "/users"
middlewares = ["auth"]
routes = [
    "GET /:id -> GetUser | params:{id:int} | query:{platform:string} | 200:User,404:Error",
    "POST / -> CreateUser | body:CreateUserRequest | 201:User,400:Error"
]

[groups.auth]
prefix = "/auth"
routes = [
    "POST /login -> Login | body:LoginRequest | 200:AuthToken,401:Error"
]

# Models definitions
[models]
User = "id:int,name:string,email:string"
Post = "id:int,title:string,description:string,date:string"

# Types definitions
[types]
CreateUserRequest = "name:string,email:string"
LoginRequest = "email:string,password:string"
PostRequest = "title:string,description:string"
AuthToken = "access_token:string,expires_in:int"
Error = "message:string,code:int"
```

## 🛠️ Installation & Usage

#### 1. Install dependencies
```bash
go mod tidy
```

#### 2. Install swag
```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

#### 3. Build the executable
**Linux/macOS:**
```bash
go build -o ApiGen cmd/main.go
```

**Windows:**
```bash
go build -o ApiGen.exe cmd/main.go
```

#### 4. Generate your Echo server
```bash
# Linux/macOS
./ApiGen -config <file.toml> -output <output.zip>

# Windows
ApiGen.exe -config <file.toml> -output <output>.zip
```

#### 5. Extract the generated server
```bash
# Unzip the generated project
unzip output/<output.zip>
cd <output>
```

#### 6. Generate swagger documentation
```bash
go get github.com/swaggo/swag@latest
swag init --dir cmd,internal,pkg --output ./docs
```

#### 7. Fetch dependencies & run server
```bash
go mod tidy
go run main.go
```

The swagger documentation is accessible at: http://localhost:8080/swagger/index.html

## 📁 Project Structure

### Generator Structure
```
apigen/
├── Dockerfile               # Docker configuration
├── docker-compose.yml       # Docker Compose setup
├── docker-build.sh          # Docker build script
├── api.example.toml         # API configuration example
├── internal/                # Internal logic code
├── config/                  # Configuration files (Docker)
│   └── api.toml             # Your API configuration
├── generated/               # Generated projects (Docker output)
└── cmd/
    └── main.go              # Generator entrypoint
```

### Generated Project Structure
The generated project includes:
```
your-api/
├── cmd/main.go
├── internal/
│   ├── config/
│   │   ├── server.go        # HTTP server configuration
│   │   ├── db.go            # Database configuration
│   │   └── gorm.go          # GORM connector and repositories
│   ├── http/
│   │   ├── controllers/     # HTTP controllers
│   │   ├── middlewares/     # Custom middlewares
│   │   └── routes/          # Route definitions
│   ├── services/            # Business logic
│   └── repositories/        # Data access layer
├── pkg/
│   └── types/               # Shared types and models
├── .env.example
├── README.md
```