# ApiGen

ApiGen is a code generator that automatically creates a complete REST API skeleton based on the Echo framework (Golang) from a simple TOML configuration file.

## 🚀 Features

- **Automatic generation** of routes, middlewares, types, responses, and documentation
- **Echo framework** integration
- **TOML-based configuration** for easy setup
- **Complete project structure** ready to use
- **Built-in documentation** generation

## 📋 Prerequisites

- Go 1.24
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

# Type definitions
[types]
User = "id:int,name:string,email:string"
CreateUserRequest = "name:string,email:string"
LoginRequest = "email:string,password:string"
AuthToken = "access_token:string,expires_in:int"
Error = "message:string,code:int"
```

## 🛠️ Installation & Usage

### 1. Install dependencies
```bash
go mod tidy
```

### 2. Build the executable

#### Linux/macOS:
```bash
go build -o ApiGen cmd/main.go
```

#### Windows:
```bash
go build -o ApiGen.exe cmd/main.go
```

### 3. Generate your Echo server

```bash
# Linux
./ApiGen -config <file.toml> -output <output.zip>

# Windows
ApiGen.exe -config <file.toml> -output <output>.zip
```

### 4. Extract the generated server

```bash
# Unzip the generated project
unzip output/<output.zip>
cd <output>
```

### 5. Generate swagger documentation

```bash
go get -u github.com/swaggo/swag
swag init
```
The swagger documentation is accessible at: http://localhost:8080/swagger/index.html

### 6. Fetch dependencies & run server
```bash
go mod tidy
go run main.go
```

## 📁 Project Structure

The generated project includes:

```
your-api/
├── main.go                   # Entrypoint
├── docs/                     # Swagger docs
├── internal/
│   ├── config/               # Configuration
│   ├── models/               # Types & structures
│   ├── handlers/             # Routes handlers
│   ├── middleware/           # Custom middlewares
│   └── routes/               # Routes configuration
├── .env.example              # Env variables
└── README.md
```