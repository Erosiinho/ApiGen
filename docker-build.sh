#!/bin/bash
# docker-build.sh - Docker version of BuildAndStart script

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Logging functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Default values (can be overridden by environment variables)
CONFIG_FILE=${CONFIG_FILE:-"api.toml"}
OUTPUT_NAME=${OUTPUT_NAME:-"myapi"}
OUTPUT_ZIP="${OUTPUT_NAME}.zip"

# Check if config file exists in mounted volume
if [ ! -f "/app/config/$CONFIG_FILE" ]; then
    log_error "Configuration file '/app/config/$CONFIG_FILE' not found"
    log_info "Make sure to mount your config directory: -v /path/to/config:/app/config"
    exit 1
fi

log_info "Starting Docker build and deployment process..."

# 1. Generate Echo server
log_info "1. Generating Echo server..."
./ApiGen -config "/app/config/$CONFIG_FILE" -output "$OUTPUT_ZIP"
log_success "Server generated: $OUTPUT_ZIP"

# 2. Extract the generated server to output directory
log_info "2. Extracting generated project..."
if [ -d "/app/output/$OUTPUT_NAME" ]; then
    log_warning "Folder '$OUTPUT_NAME' already exists, removing..."
    rm -rf "/app/output/$OUTPUT_NAME"
fi

# Extract to output directory (mapped volume)
cd /app/output
unzip -q "/app/output/$OUTPUT_ZIP"

# Find the extracted directory name and rename if necessary
EXTRACTED_DIR=$(ls -d */ | head -n 1 | sed 's|/$||')
if [ "$EXTRACTED_DIR" != "$OUTPUT_NAME" ]; then
    mv "$EXTRACTED_DIR" "$OUTPUT_NAME"
fi

log_success "Project extracted to: /app/output/$OUTPUT_NAME"

# 3. Navigate to project directory
cd "/app/output/$OUTPUT_NAME"
log_info "3. Setting up the generated project..."

# 4. Initialize go module if needed
if [ ! -f "go.mod" ]; then
    go mod init "$OUTPUT_NAME"
fi

# 5. Generate swagger documentation
log_info "4. Generating Swagger documentation..."
swag init
log_success "Swagger documentation generated"

# 6. Install dependencies
log_info "5. Installing project dependencies..."
go mod tidy
log_success "Dependencies installed"

# 7. Copy .env file if exists
if [ -f ".env.example" ]; then
    cp .env.example .env
    log_info "Environment file created from .env.example"
fi

# 8. Start the server
log_info "6. Starting server..."
log_success "Server starting! Will be accessible at:"
log_success "  - API: http://localhost:8080"
log_success "  - Swagger: http://localhost:8080/swagger/index.html"
log_info "Press Ctrl+C to stop the server"

# Run the server
go run main.go