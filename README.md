# Arcade - Go Monorepo

A Go monorepo project managed with [mise](https://mise.jdx.dev/) for efficient development workflow and tooling.

## Project Structure

```
arcade/
├── apps/                    # Application modules
│   ├── api/                # API service (port 8080)
│   └── web/                # Web service (port 8081)
├── deployments/            # Docker compose configurations
├── mise/                   # Mise configuration and tasks
│   ├── config.toml         # Main mise configuration
│   └── tasks/              # Custom mise tasks
└── .golangci.yml          # Go linting configuration
```

## Prerequisites

- [mise](https://mise.jdx.dev/) installed
- Docker and Docker Compose

## Getting Started

### 1. Install Tools

```bash
# Install Go toolchain and dependencies
mise install
```

### 2. Initialize Workspace

```bash
# Initialize Go workspace with all apps
mise run workspace:init
```

### 3. Run Services

```bash
# Start all services with Docker
mise run docker:up

# Or run individual services locally
mise run --cd apps/api dev       # API on :8080
mise run --cd apps/web dev       # Web on :8081
```

## Available Commands

### Workspace Management
- `mise run workspace:init` - Initialize Go workspace with all apps
- `mise run workspace:sync` - Sync workspace with existing apps
- `mise run clean` - Clean build artifacts

### Docker Operations
- `mise run docker:up` - Start all services
- `mise run docker:down` - Stop all services  
- `mise run docker:logs` - Show logs for all services
- `mise run docker:logs --app=api` - Show logs for specific app

### Code Generation
- `mise run generate:app <name>` - Create a new Go application
- `mise run g:app <name>` - Alias for generate:app

## Services

### API Service
- **Port**: 8080
- **Module**: `jubrasil/arcade/api`
- **Health Check**: `http://localhost:8080/`

### Web Service  
- **Port**: 8081
- **Module**: `jubrasil/arcade/web`
- **Health Check**: `http://localhost:8081/`
- **Dependencies**: API service

## Development

### Creating a New App

```bash
# Generate a new Go application
mise run generate:app myservice

# This creates:
# - apps/myservice/
# - Go module initialization
# - Basic main.go
# - Dockerfile
# - mise configuration
# - Test files
```

### Code Quality

The project includes:
- **golangci-lint** for code linting
- **Health checks** for services
- **Docker support** for consistent environments

### Environment Configuration

- Go version: 1.25.1
- Apps directory: `apps/`
- Production environment variables set in docker-compose

## Docker Network

All services run in a custom Docker network named `arcade-network` for service-to-service communication.

## Contributing

1. Create new applications using `mise run generate:app <name>`
2. Follow the existing project structure
3. Ensure services include proper health checks
4. Update workspace after adding new modules: `mise run workspace:sync`