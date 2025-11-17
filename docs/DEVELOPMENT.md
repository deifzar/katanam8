# KatanaM8 Development Guide

*Last Updated: 2025-11-07*
*Generated: 2025-01-18*

## Overview

This document provides comprehensive development guidance for the KatanaM8 project, including setup instructions, development workflows, coding standards, and best practices.

### Recent Development Updates (November 2025)
- ✅ **Manual Message Acknowledgment** - Reliable message processing with ACK/NACK (Nov 12, 2025)
- ✅ **Connection Pooling** - AMQP connection pool implemented (see [pkg/amqpM8/](../pkg/amqpM8/))
- ✅ **Health Probes** - `/health` and `/ready` endpoints for Kubernetes
- ✅ **Panic Recovery** - Defer functions in scan operations
- ✅ **Docker Support** - Multi-stage build with Go 1.23 and Alpine 3.20
- 🔴 **Testing** - 0% coverage (critical gap - highest priority for contributors)
- **Codebase Stats**: ~4,300 LOC across 13 packages

## Prerequisites

### System Requirements
- **Go**: Version 1.21.5 or later
- **PostgreSQL**: Version 12+ for database operations
- **RabbitMQ**: Version 3.8+ for message queuing
- **Docker**: For containerized development (optional)
- **Git**: For version control

### External Services
- **Discord**: Bot token and webhook configuration
- **BurpSuite**: Professional edition for proxy integration

## Development Environment Setup

### 1. Clone and Initial Setup
```bash
# Clone the repository
git clone <repository-url>
cd KatanaM8

# Install Go dependencies
go mod download
go mod tidy

# Verify installation
go version
go env GOPATH
```

### 2. Database Setup
```bash
# Install PostgreSQL (Ubuntu/Debian)
sudo apt-get install postgresql postgresql-contrib

# Create database and user
sudo -u postgres createdb cptm8
sudo -u postgres createuser --interactive cpt_dbuser

# Connect and configure
sudo -u postgres psql
\password cpt_dbuser
GRANT ALL PRIVILEGES ON DATABASE cptm8 TO cpt_dbuser;
\q
```

### 3. RabbitMQ Setup
```bash
# Install RabbitMQ
sudo apt-get install rabbitmq-server

# Enable management plugin
sudo rabbitmq-plugins enable rabbitmq_management

# Create user
sudo rabbitmqctl add_user deifzar deifzar85
sudo rabbitmqctl set_user_tags deifzar administrator
sudo rabbitmqctl set_permissions -p / deifzar ".*" ".*" ".*"

# Access management UI: http://localhost:15672
```

**Manual Acknowledgment Configuration** (Added Nov 12, 2025):

KatanaM8 now uses manual message acknowledgment for reliable message processing. Configure in `configuration.yaml`:

```yaml
ORCHESTRATORM8:
  katanam8:
    Queue:
      - "katanam8_consumer"  # Consumer name
      - "katanam8"           # Queue name
      - "false"              # autoACK (false = manual mode, recommended)
    Routing-keys:
      - "cptm8.katanam8.#"
```

**Key Points**:
- `autoACK: false` enables manual acknowledgment mode (default)
- Messages are ACKed only after successful scan completion
- Failed scans trigger NACK with requeue for retry
- Permanent failures (no handler) send to DLQ if configured

### 4. Configuration Setup
```bash
# Create environment-specific configuration
cp configuration.yaml configuration.local.yaml

# Set environment variables (recommended)
export DISCORD_BOT_TOKEN="your_bot_token_here"
export DISCORD_WEBHOOK_URL="your_webhook_url_here"
export DB_HOST="localhost"
export DB_PORT="5432"
export DB_NAME="cptm8"
export DB_USER="cpt_dbuser"
export DB_PASSWORD="your_password_here"
export RABBITMQ_HOST="localhost"
export RABBITMQ_PORT="5672"
export RABBITMQ_USER="your_user"
export RABBITMQ_PASSWORD="your_password"
```

## Development Workflow

### 1. Branch Management
```bash
# Create feature branch
git checkout -b feature/your-feature-name

# Regular commits with meaningful messages
git add .
git commit -m "feat: add user authentication middleware"

# Push and create PR
git push origin feature/your-feature-name
```

### 2. Code Quality Checks
```bash
# Format code
go fmt ./...

# Run linter
golangci-lint run

# Static analysis
go vet ./...

# Security scan
gosec ./...

# Dependency vulnerabilities
govulncheck ./...
```

### 3. Testing
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run specific package tests
go test ./pkg/api8/...

# Run with verbose output
go test -v ./...
```

### 4. Building and Running
```bash
# Build for development
go build -o bin/katanam8 .

# Run with development configuration
./bin/katanam8 launch --ip 127.0.0.1 --port 8002

# Build for production
go build -ldflags="-s -w" -o bin/katanam8 .

# Cross-compile for Linux
GOOS=linux GOARCH=amd64 go build -o bin/katanam8-linux .
```

## Coding Standards

### 1. Go Code Style
```go
// Package naming: lowercase, single word
package controller8

// Function naming: camelCase, descriptive
func InitCrawlerOptions(endpoints []model8.Endpoint8) error {
    // Implementation
}

// Constants: CamelCase
const (
    DefaultTimeout = 30 * time.Second
    MaxRetries    = 3
)

// Error handling: always check errors
db, err := sql.Open("postgres", connString)
if err != nil {
    return fmt.Errorf("failed to open database: %w", err)
}
defer db.Close()
```

### 2. Interface Design
```go
// Interface naming: add "Interface" suffix
type AmqpM8Interface interface {
    Connect() error
    Disconnect() error
    PublishMessage(exchange, routingKey string, message interface{}) error
}

// Implementation
type AmqpM8Impl struct {
    conn *amqp.Connection
    ch   *amqp.Channel
}

func (a *AmqpM8Impl) Connect() error {
    // Implementation
}
```

### 3. Error Handling Patterns
```go
// Wrap errors with context
func (db *Db8) GetEndpoint(id uuid.UUID) (*model8.Endpoint8, error) {
    query := "SELECT * FROM endpoints WHERE id = $1"
    row := db.conn.QueryRow(query, id)
    
    var endpoint model8.Endpoint8
    err := row.Scan(&endpoint.ID, &endpoint.URL, &endpoint.Method)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("endpoint not found: %w", err)
        }
        return nil, fmt.Errorf("failed to scan endpoint: %w", err)
    }
    
    return &endpoint, nil
}
```

### 4. Logging Standards
```go
// Use structured logging
log8.BaseLogger.Info().
    Str("component", "api8").
    Str("endpoint", "/scan").
    Str("method", "GET").
    Dur("duration", time.Since(start)).
    Msg("Request processed successfully")

// Error logging with context
log8.BaseLogger.Error().
    Err(err).
    Str("component", "db8").
    Str("operation", "get_endpoint").
    Str("endpoint_id", id.String()).
    Msg("Failed to retrieve endpoint")
```

## Package-Specific Development Notes

### api8 Package
```go
// HTTP handler pattern
func (a *Api8) HandleScan(c *gin.Context) {
    // 1. Validate input
    var req ScanRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": "Invalid request"})
        return
    }
    
    // 2. Process business logic
    result, err := a.service.ProcessScan(req)
    if err != nil {
        log8.BaseLogger.Error().Err(err).Msg("Scan processing failed")
        c.JSON(500, gin.H{"error": "Internal server error"})
        return
    }
    
    // 3. Return response
    c.JSON(200, result)
}
```

### controller8 Package
```go
// Business logic separation
func (c *Controller8) ProcessCrawl(endpoints []model8.Endpoint8) error {
    // 1. Validate inputs
    if len(endpoints) == 0 {
        return errors.New("no endpoints provided")
    }
    
    // 2. Initialize resources
    crawler, err := c.initCrawler()
    if err != nil {
        return fmt.Errorf("failed to initialize crawler: %w", err)
    }
    defer crawler.Close()
    
    // 3. Process with proper error handling
    for _, endpoint := range endpoints {
        if err := c.crawlEndpoint(endpoint); err != nil {
            log8.BaseLogger.Error().
                Err(err).
                Str("endpoint", endpoint.URL).
                Msg("Failed to crawl endpoint")
            continue
        }
    }
    
    return nil
}
```

### db8 Package
```go
// Database operation pattern
func (d *Db8) CreateEndpoint(endpoint *model8.Endpoint8) error {
    tx, err := d.conn.Begin()
    if err != nil {
        return fmt.Errorf("failed to begin transaction: %w", err)
    }
    defer tx.Rollback()
    
    query := `INSERT INTO endpoints (id, url, method, created_at) 
              VALUES ($1, $2, $3, $4)`
    
    _, err = tx.Exec(query, endpoint.ID, endpoint.URL, endpoint.Method, time.Now())
    if err != nil {
        return fmt.Errorf("failed to insert endpoint: %w", err)
    }
    
    return tx.Commit()
}
```

## Testing Guidelines

### 1. Unit Test Structure
```go
// Test file naming: *_test.go
func TestController8_ProcessCrawl(t *testing.T) {
    tests := []struct {
        name      string
        endpoints []model8.Endpoint8
        wantErr   bool
    }{
        {
            name:      "empty endpoints",
            endpoints: []model8.Endpoint8{},
            wantErr:   true,
        },
        {
            name: "valid endpoints",
            endpoints: []model8.Endpoint8{
                {URL: "https://example.com", Method: "GET"},
            },
            wantErr: false,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            c := &Controller8{}
            err := c.ProcessCrawl(tt.endpoints)
            if (err != nil) != tt.wantErr {
                t.Errorf("ProcessCrawl() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

### 2. Integration Test Setup
```go
// Test database setup
func setupTestDB(t *testing.T) *sql.DB {
    db, err := sql.Open("postgres", "postgresql://test:test@localhost/test_db?sslmode=disable")
    if err != nil {
        t.Fatalf("Failed to open test database: %v", err)
    }
    
    // Run migrations
    if err := runMigrations(db); err != nil {
        t.Fatalf("Failed to run migrations: %v", err)
    }
    
    return db
}

func teardownTestDB(t *testing.T, db *sql.DB) {
    if err := db.Close(); err != nil {
        t.Errorf("Failed to close test database: %v", err)
    }
}
```

### 3. Mock Setup
```go
// Mock interfaces for testing
type MockAmqpM8 struct {
    mock.Mock
}

func (m *MockAmqpM8) PublishMessage(exchange, routingKey string, message interface{}) error {
    args := m.Called(exchange, routingKey, message)
    return args.Error(0)
}

// Usage in tests
func TestNotificationService_SendNotification(t *testing.T) {
    mockAmqp := new(MockAmqpM8)
    mockAmqp.On("PublishMessage", "notification", "app.error.high", mock.Anything).Return(nil)
    
    service := &NotificationService{amqp: mockAmqp}
    err := service.SendNotification("test message", "high")
    
    assert.NoError(t, err)
    mockAmqp.AssertExpectations(t)
}
```

## Debugging and Troubleshooting

### 1. Debug Configuration
```go
// Enable debug logging
export LOG_LEVEL=0  // Debug level
export APP_ENV=DEV  // Development environment

// Use debugger
go install github.com/go-delve/delve/cmd/dlv@latest
dlv debug . -- launch --ip 127.0.0.1 --port 8002
```

### 2. Common Issues

#### Database Connection Issues
```bash
# Check PostgreSQL status
sudo systemctl status postgresql

# Check connection
psql -h localhost -U cpt_dbuser -d cptm8

# View logs
sudo tail -f /var/log/postgresql/postgresql-*.log
```

#### RabbitMQ Connection Issues
```bash
# Check RabbitMQ status
sudo systemctl status rabbitmq-server

# View logs
sudo journalctl -u rabbitmq-server -f

# Management interface
curl -u deifzar:deifzar85 http://localhost:15672/api/queues

# Check message acknowledgment status (Manual ACK mode)
# View unacknowledged messages
curl -u deifzar:deifzar85 http://localhost:15672/api/queues/%2f/katanam8 | jq '.messages_unacknowledged'

# View consumer details (check for manual ack consumers)
curl -u deifzar:deifzar85 http://localhost:15672/api/consumers | jq '.[] | select(.queue.name == "katanam8")'

# Manually purge queue (USE WITH CAUTION)
curl -u deifzar:deifzar85 -X DELETE http://localhost:15672/api/queues/%2f/katanam8/contents
```

**Manual ACK Debugging** (Added Nov 12, 2025):
```bash
# Check application logs for delivery tag tracking
grep "deliveryTag:" log/katanam8.log

# Verify ACK/NACK patterns
grep -E "(ACK|NACK)" log/katanam8.log | tail -20

# Monitor scan completion and acknowledgment
grep -E "(Scan completed|ACK|NACK)" log/katanam8.log | tail -50
```

#### Memory Issues
```bash
# Profile memory usage
go tool pprof http://localhost:8002/debug/pprof/heap

# Check for goroutine leaks
go tool pprof http://localhost:8002/debug/pprof/goroutine
```

### 3. Performance Profiling
```go
// Add pprof endpoint
import _ "net/http/pprof"

func (a *Api8) Routes() {
    r := gin.Default()
    
    // Add pprof routes in development
    if viper.GetString("APP_ENV") == "DEV" {
        pprof.Register(r)
    }
    
    // Your routes...
}
```

## CI/CD Pipeline

### 1. GitHub Actions Workflow
```yaml
# .github/workflows/ci.yml
name: CI/CD Pipeline

on:
  push:
    branches: [ main, develop ]
  pull_request:
    branches: [ main ]

jobs:
  test:
    runs-on: ubuntu-latest
    
    services:
      postgres:
        image: postgres:13
        env:
          POSTGRES_PASSWORD: postgres
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
    
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Go
      uses: actions/setup-go@v3
      with:
        go-version: 1.21
    
    - name: Run tests
      run: |
        go test -v ./...
        go test -race ./...
        go test -coverprofile=coverage.out ./...
    
    - name: Upload coverage
      uses: codecov/codecov-action@v3
      with:
        file: ./coverage.out
```

### 2. Pre-commit Hooks
```bash
# Install pre-commit
pip install pre-commit

# Create .pre-commit-config.yaml
cat > .pre-commit-config.yaml << EOF
repos:
  - repo: local
    hooks:
      - id: go-fmt
        name: go-fmt
        entry: go fmt ./...
        language: system
        pass_filenames: false
      - id: go-vet
        name: go-vet
        entry: go vet ./...
        language: system
        pass_filenames: false
      - id: gosec
        name: gosec
        entry: gosec ./...
        language: system
        pass_filenames: false
EOF

# Install hooks
pre-commit install
```

## Development Best Practices

### 1. Code Organization
- Keep functions small and focused (< 50 lines)
- Use meaningful names for variables and functions
- Group related functionality into packages
- Implement proper error handling
- Use interfaces for testability

### 2. Security Considerations
- Never commit secrets or credentials
- Use environment variables for sensitive data
- Implement input validation
- Use parameterized queries
- Log security events

### 3. Performance Optimization
- Use connection pooling for databases
- Implement proper caching strategies
- Use worker pools for concurrent operations
- Profile regularly for bottlenecks
- Monitor resource usage

### 4. Documentation
- Document public APIs
- Add inline comments for complex logic
- Update documentation with code changes
- Include examples in documentation
- Keep README up to date

## Tools and Extensions

### 1. Recommended VS Code Extensions
- Go (official Go extension)
- REST Client (for API testing)
- PostgreSQL (database management)
- GitLens (enhanced Git integration)
- Thunder Client (API testing)

### 2. Useful Development Tools
```bash
# Install development tools
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install github.com/securecodewarrior/gosec/cmd/gosec@latest
go install golang.org/x/vuln/cmd/govulncheck@latest
go install github.com/go-delve/delve/cmd/dlv@latest
```

### 3. Database Tools
- pgAdmin (PostgreSQL management)
- DBeaver (universal database tool)
- Postico (macOS PostgreSQL client)

### 4. API Testing Tools
- Postman
- Insomnia
- curl with JSON formatting

## Support and Resources

### 1. Documentation
- Go documentation: https://golang.org/doc/
- Gin framework: https://gin-gonic.com/docs/
- PostgreSQL: https://www.postgresql.org/docs/
- RabbitMQ: https://www.rabbitmq.com/documentation.html

### 2. Community Resources
- Go community: https://golang.org/community/
- Stack Overflow: https://stackoverflow.com/questions/tagged/go
- Reddit: r/golang
- Discord: Gophers Slack

### 3. Project-Specific Resources
- Issue tracker: GitHub Issues
- Code reviews: GitHub Pull Requests
- Documentation: `docs/` folder
- Chat: Discord channel (if applicable)

This development guide provides a comprehensive foundation for working with the KatanaM8 codebase. Regular updates to this document ensure it remains current with project evolution and best practices.