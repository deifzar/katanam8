# KatanaM8 Architecture Documentation

*Last Updated: 2025-11-07*
*Generated: 2025-01-18*

## System Overview

KatanaM8 is a Go-based security reconnaissance microservice designed to orchestrate web crawling operations using ProjectDiscovery's Katana library. The system follows a message-driven architecture with **connection pooling**, clear separation of concerns, and external service integration.

**Key Architectural Features (November 2025)**:
- ✅ **AMQP Connection Pooling** - Robust connection management with health monitoring
- ✅ **Health Probes** - Kubernetes-ready liveness and readiness endpoints
- ✅ **Graceful Shutdown** - Signal handling for SIGINT/SIGTERM
- ✅ **Panic Recovery** - Defer functions with state tracking
- **Codebase Stats**: ~4,300 LOC across 13 packages
- **Go Version**: 1.21.5+

## High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│                           KatanaM8 System                                │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐                │
│  │    API      │    │  Controller │    │    Model    │                │
│  │   Gateway   │◄──►│   Layer     │◄──►│    Layer    │                │
│  │   (Gin)     │    │             │    │             │                │
│  └─────────────┘    └─────────────┘    └─────────────┘                │
│         │                   │                   │                      │
│         ▼                   ▼                   ▼                      │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐                │
│  │    Log      │    │ Orchestrator│    │  Database   │                │
│  │   Service   │    │   Service   │    │   Layer     │                │
│  │  (Zerolog)  │    │  (AMQP)     │    │ (PostgreSQL)│                │
│  └─────────────┘    └─────────────┘    └─────────────┘                │
│                             │                   │                      │
│                             ▼                   ▼                      │
│                    ┌─────────────┐    ┌─────────────┐                │
│                    │  Message    │    │ Notification│                │
│                    │   Queue     │    │   Service   │                │
│                    │ (RabbitMQ)  │    │  (Discord)  │                │
│                    └─────────────┘    └─────────────┘                │
│                                                                         │
├─────────────────────────────────────────────────────────────────────────┤
│                        External Services                                │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐                │
│  │   Katana    │    │  BurpSuite  │    │   Target    │                │
│  │   Library   │    │    Proxy    │    │  Websites   │                │
│  │             │    │             │    │             │                │
│  └─────────────┘    └─────────────┘    └─────────────┘                │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```

## Component Architecture

### 1. API Layer (api8 Package)

#### Responsibilities
- HTTP request handling and routing
- Request validation and response formatting
- Authentication and authorization (future implementation)
- Rate limiting and throttling (future implementation)

#### Key Components
```go
type Api8 struct {
    Cnfg   *viper.Viper     // Configuration management
    DB     *sql.DB          // Database connection
    Router *gin.Engine      // HTTP router
}
```

#### API Endpoints
```
GET    /scan                    - Trigger full system scan
GET    /domain/:id/crawl        - Crawl specific domain
GET    /hostname/:id/crawl      - Crawl specific hostname  
GET    /endpoint/:id/crawl      - Crawl specific endpoint
```

#### Request Flow
```
HTTP Request → Gin Router → Controller → Business Logic → Database → Response
```

### 2. Controller Layer (controller8 Package)

#### Responsibilities
- Business logic orchestration
- Katana integration and configuration
- Crawl result processing
- Error handling and logging

#### Key Components
```go
type Controller8Katanamate struct {
    Db           *sql.DB                      // Database connection
    Config       *viper.Viper                 // Configuration
    OutputResult map[string]*model8.Sitemap8  // Crawl results
}
```

#### Processing Pipeline
```
Request → Validation → Crawl Configuration → Katana Execution → 
Result Processing → Database Storage → Notification
```

### 3. Model Layer (model8 Package)

#### Data Models
```go
// Core domain models
type Endpoint8 struct {
    ID       uuid.UUID
    URL      string
    Method   string
    DomainID uuid.UUID
}

type Resource8 struct {
    Endpoint   string
    Method     string
    Parameters []string
    RawRequest string
    Hash       []byte
}

type Sitemap8 struct {
    Sitemap []Resource8
}

// Notification models
type Notification8 struct {
    Userrole string
    Type     string
    Message  string
    Metadata NotificationMetadata8
}
```

#### Model Relationships
```
Domain8 (1) ──► (N) Hostname8 (1) ──► (N) Endpoint8 (1) ──► (N) Resource8
```

### 4. Database Layer (db8 Package)

#### Database Schema
```sql
-- Core tables
CREATE TABLE domains (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE hostnames (
    id UUID PRIMARY KEY,
    hostname VARCHAR(255) NOT NULL,
    domain_id UUID REFERENCES domains(id),
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE endpoints (
    id UUID PRIMARY KEY,
    url TEXT NOT NULL,
    method VARCHAR(10) NOT NULL,
    hostname_id UUID REFERENCES hostnames(id),
    domain_id UUID REFERENCES domains(id),
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE resources (
    id UUID PRIMARY KEY,
    endpoint_id UUID REFERENCES endpoints(id),
    parameters TEXT[],
    raw_request TEXT,
    hash BYTEA,
    created_at TIMESTAMP DEFAULT NOW()
);
```

#### Database Operations
```go
// Database access patterns
type Db8Endpoint8Interface interface {
    GetAllHTTPEndpoints() ([]model8.Endpoint8, error)
    GetAllHTTPByDomainID(id uuid.UUID) ([]model8.Endpoint8, error)
    GetAllHTTPByHostnameID(id uuid.UUID) ([]model8.Endpoint8, error)
    GetOneEndpointByID(id uuid.UUID) (model8.Endpoint8, error)
}
```

### 5. Message Queue Architecture (orchestrator8 Package)

#### AMQP Topology
```
┌─────────────────────────────────────────────────────────────────────┐
│                        AMQP Message Flow                             │
├─────────────────────────────────────────────────────────────────────┤
│                                                                     │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐            │
│  │   cptm8     │    │notification │    │   Service   │            │
│  │  Exchange   │    │  Exchange   │    │   Queues    │            │
│  │   (topic)   │    │   (topic)   │    │             │            │
│  └─────────────┘    └─────────────┘    └─────────────┘            │
│         │                   │                   │                  │
│         ▼                   ▼                   ▼                  │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐            │
│  │  katanam8   │    │notification │    │    num8     │            │
│  │   Queue     │    │   Queue     │    │   Queue     │            │
│  │ (manual ACK)│    │             │    │             │            │
│  └─────────────┘    └─────────────┘    └─────────────┘            │
│                                                                     │
└─────────────────────────────────────────────────────────────────────┘
```

#### Manual Acknowledgment Mode (Added Nov 2025)

The service now implements **manual message acknowledgment** for reliable message processing:

**Configuration**: `autoACK: false` (default) in `ORCHESTRATORM8.katanam8.Queue` settings

**ACK/NACK Flow**:
```
Message Received → Handler Invocation → Scan Execution → Completion → ACK/NACK

Handler Success:
  └─► Wait for scan completion (deliveryTag tracked)
      └─► Scan completes successfully → ACK message
      └─► Scan fails/panics → NACK message (requeue=true)

Handler Error:
  └─► Immediate NACK (requeue=true) - Retry eligible

No Handler Found:
  └─► Immediate NACK (requeue=false) - Permanent failure, send to DLQ
```

**Delivery Tag Tracking**: Messages include `X-RabbitMQ-Delivery-Tag` header passed from orchestrator to controller for end-to-end tracking.

#### Routing Keys
```
# Service coordination
cptm8.katanam8.#       - KatanaM8 service messages
cptm8.num8.#           - Num8 service messages

# Notification routing
app.error.urgent       - Urgent error notifications
app.error.high         - High priority error notifications
app.security.critical  - Critical security notifications
```

#### Message Patterns
```go
// Service orchestration message
type ServiceMessage struct {
    ServiceName string      `json:"service_name"`
    Operation   string      `json:"operation"`
    Payload     interface{} `json:"payload"`
    Timestamp   time.Time   `json:"timestamp"`
}

// Notification message
type NotificationMessage struct {
    Type     string    `json:"type"`
    Severity string    `json:"severity"`
    Message  string    `json:"message"`
    Source   string    `json:"source"`
    Time     time.Time `json:"timestamp"`
}
```

#### Manual ACK Implementation Details

**Orchestrator Methods** (Added Nov 2025):
```go
// AckScanCompletion acknowledges a scan based on completion status
func (o *Orchestrator8) AckScanCompletion(deliveryTag uint64, scanCompleted bool) error

// NackScanMessage rejects a message with optional requeue
func (o *Orchestrator8) NackScanMessage(deliveryTag uint64, requeue bool) error
```

**Controller Integration**:
```go
// Extract delivery tag from RabbitMQ message header
deliveryTagStr := c.GetHeader("X-RabbitMQ-Delivery-Tag")
deliveryTag, _ := strconv.ParseUint(deliveryTagStr, 10, 64)

// Pass to scan function for tracking
go m.RunKatanamate(fullScan, endpoints, options, deliveryTag)

// ACK/NACK based on scan outcome
if scanCompleted {
    m.Orch.AckScanCompletion(deliveryTag, true)  // Success
} else {
    m.Orch.AckScanCompletion(deliveryTag, false) // Failure - requeue
}
```

**AMQP Pool Handler Logic**:
```go
// In ConsumeWithContext (pooled_amqp.go)
if handler(msg) != nil {
    // Handler error - NACK with requeue
    msg.Nack(false, true)
} else {
    // Handler success - Wait for scan completion
    // ACK happens later via orchestrator.AckScanCompletion()
}

// No handler found - NACK without requeue (DLQ)
if !handlerExists {
    msg.Nack(false, false)
}
```

**Benefits**:
- **At-least-once delivery**: Messages requeued on failure
- **Crash recovery**: Unacknowledged messages automatically redelivered
- **Visibility**: Delivery tags tracked through entire scan lifecycle
- **Dead Letter Queue support**: Permanent failures sent to DLQ (requeue=false)

### 6. Configuration Management (configparser Package)

#### Configuration Structure
```yaml
# Application configuration
APP_ENV: DEV
LOG_LEVEL: "0"

# Service orchestration
ORCHESTRATORM8:
  Services:
    katanam8: "http://127.0.0.1:8002"
    num8: "http://127.0.0.1:8003"
  Exchanges:
    cptm8: "topic"
    notification: "topic"

# Crawler configuration
KATANAM8:
  MaxDepth: 10
  Concurrency: 10
  Parallelism: 10
  RateLimit: 150
  Timeout: 15

# External services
Database:
  location: "localhost"
  port: 5432
  database: "cptm8"
  username: "cpt_dbuser"
  password: "!!cpt!!"

RabbitMQ:
  location: "localhost"
  port: 5672
  username: "deifzar"
  password: "deifzar85"

Discord:
  webhookURL: "https://discord.com/api/webhooks/..."
  botToken: "MTIx..."
```

#### Configuration Loading
```go
func InitConfigParser() (*viper.Viper, error) {
    v := viper.New()
    v.AddConfigPath(".")
    v.SetConfigType("yaml")
    v.SetConfigName("configuration")
    
    // Enable hot-reloading
    v.OnConfigChange(func(e fsnotify.Event) {
        log.Println("Config file changed:", e.Name)
    })
    v.WatchConfig()
    
    return v, v.ReadInConfig()
}
```

### 7. Logging Architecture (log8 Package)

#### Logging Strategy
```go
// Structured logging with zerolog
var BaseLogger zerolog.Logger

func GetLogger() zerolog.Logger {
    // Configure based on environment
    var output io.Writer
    if env == "PROD" {
        output = &lumberjack.Logger{
            Filename:   "log/katanam8.log",
            MaxSize:    100, // MB
            MaxBackups: 3,
            Compress:   false,
        }
    } else {
        output = zerolog.MultiLevelWriter(fileLogger, os.Stderr)
    }
    
    return zerolog.New(output).
        Level(zerolog.Level(logLevel)).
        With().
        Timestamp().
        Caller().
        Str("service", "KATANAM8").
        Logger()
}
```

#### Logging Patterns
```go
// Structured logging examples
log8.BaseLogger.Info().
    Str("component", "controller8").
    Str("operation", "crawl").
    Str("endpoint", endpoint.URL).
    Dur("duration", time.Since(start)).
    Msg("Crawl completed successfully")

log8.BaseLogger.Error().
    Err(err).
    Str("component", "db8").
    Str("operation", "get_endpoints").
    Str("domain_id", domainID.String()).
    Msg("Failed to retrieve endpoints")
```

### 8. Notification System (notification8 Package)

#### Notification Architecture
```go
type NotificationService struct {
    orchestrator Orchestrator8Interface
}

// Notification types
const (
    Security NotificationEvent = "security"
    Error    NotificationEvent = "error"
    Warning  NotificationEvent = "warning"
    Info     NotificationEvent = "info"
)

// Severity levels
const (
    Critical = "critical"
    High     = "high"
    Medium   = "medium"
    Low      = "low"
)
```

#### Notification Flow
```
Event → Notification Service → AMQP Message → External Service (Discord)
```

## Integration Architecture

### 1. Katana Library Integration

#### Crawler Configuration
```go
// Katana options mapping
optionsKatana := &types.Options{
    URLs:                  config.GetStringSlice("KATANAM8.URLs"),
    MaxDepth:             config.GetInt("KATANAM8.MaxDepth"),
    Concurrency:          config.GetInt("KATANAM8.Concurrency"),
    Parallelism:          config.GetInt("KATANAM8.Parallelism"),
    RateLimit:            config.GetInt("KATANAM8.RateLimit"),
    Timeout:              config.GetInt("KATANAM8.Timeout"),
    ExtensionFilter:      config.GetStringSlice("KATANAM8.ExtensionFilter"),
    OutputFilterCondition: config.GetString("KATANAM8.OutputFilterCondition"),
    
    // Result callback
    OnResult: func(result output.Result) {
        // Process and store results
    },
}
```

#### Result Processing Pipeline
```
Katana Result → URL Parsing → Parameter Extraction → 
Hash Generation → Deduplication → Database Storage
```

### 2. BurpSuite Integration

#### Proxy Integration
```go
type Controller8Burpmate struct {
    BurpAPILocation   string
    BurpProxyLocation string
}

// BurpSuite operations
func (c *Controller8Burpmate) GetSitemapByURLPrefix(url string) (*model8.Sitemap8, error)
func (c *Controller8Burpmate) SendSitemap(sitemap *model8.Sitemap8) error
```

#### Integration Flow
```
Katana Results → BurpSuite Sitemap Comparison → 
Difference Calculation → New Endpoints → BurpSuite Proxy
```

### 3. Discord Integration

#### Bot Integration
```go
type Discord8 struct {
    WebhookURL   string
    WebhookID    string
    BotToken     string
    ChannelID    string
}

// Discord operations
func (d *Discord8) SendMessage(message string) error
func (d *Discord8) SendEmbed(embed *discordgo.MessageEmbed) error
```

#### Notification Types
- **System notifications**: Errors, warnings, status updates
- **Scan notifications**: Crawl start/completion, results summary
- **Security notifications**: Security events, alerts

## Data Flow Architecture

### 1. Crawl Request Flow
```
HTTP Request → API Validation → Database Query → 
Crawler Configuration → Katana Execution → 
Result Processing → Database Storage → 
BurpSuite Integration → Discord Notification
```

### 2. Message Flow
```
Service Event → Orchestrator → AMQP Exchange → 
Queue Routing → Consumer Processing → 
Action Execution → Result Notification
```

### 3. Error Flow
```
Error Occurrence → Logging → Notification Service → 
AMQP Message → Discord Webhook → 
User Notification
```

## Security Architecture

### 1. Authentication & Authorization
```go
// Future implementation
type AuthMiddleware struct {
    jwtSecret []byte
}

func (a *AuthMiddleware) ValidateToken(token string) (*Claims, error)
func (a *AuthMiddleware) RequireRole(role string) gin.HandlerFunc
```

### 2. Input Validation
```go
// Validation patterns
func ValidateUUID(id string) error
func ValidateURL(url string) error
func SanitizeInput(input string) string
```

### 3. Database Security
```go
// Parameterized queries
stmt, err := db.Prepare("SELECT * FROM endpoints WHERE domain_id = $1")
```

## Deployment Architecture

### 1. Container Architecture
```dockerfile
# Multi-stage build
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o katanam8 .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/katanam8 .
EXPOSE 8002
CMD ["./katanam8", "launch"]
```

### 2. Service Dependencies
```yaml
# docker-compose.yml
version: '3.8'
services:
  katanam8:
    build: .
    ports:
      - "8002:8002"
    depends_on:
      - postgres
      - rabbitmq
    environment:
      - DB_HOST=postgres
      - RABBITMQ_HOST=rabbitmq
  
  postgres:
    image: postgres:13
    environment:
      POSTGRES_DB: cptm8
      POSTGRES_USER: cpt_dbuser
      POSTGRES_PASSWORD: secure_password
    volumes:
      - postgres_data:/var/lib/postgresql/data
  
  rabbitmq:
    image: rabbitmq:3-management
    ports:
      - "15672:15672"
    environment:
      RABBITMQ_DEFAULT_USER: deifzar
      RABBITMQ_DEFAULT_PASS: secure_password
```

## Scalability Considerations

### 1. Horizontal Scaling
- **Load Balancing**: Multiple API instances behind load balancer
- **Database Scaling**: Read replicas for query distribution
- **Message Queue**: RabbitMQ clustering for high availability

### 2. Vertical Scaling
- **Connection Pooling**: Database and AMQP connection pools
- **Worker Pools**: Limited goroutines for concurrent processing
- **Caching**: Redis for frequently accessed data

### 3. Performance Optimization
- **Database Indexing**: Optimized queries with proper indexes
- **HTTP Client Reuse**: Connection pooling for external requests
- **Memory Management**: Object pooling for frequent allocations

## Monitoring and Observability

### 1. Metrics Collection
```go
// Prometheus metrics
var (
    httpRequestsTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total HTTP requests",
        },
        []string{"method", "endpoint", "status"},
    )
    
    crawlDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "crawl_duration_seconds",
            Help: "Crawl operation duration",
        },
        []string{"endpoint"},
    )
)
```

### 2. Health Checks
```go
// Health check endpoints
func (a *Api8) HealthCheck(c *gin.Context) {
    health := map[string]string{
        "status":   "healthy",
        "database": a.checkDatabase(),
        "amqp":     a.checkAMQP(),
        "version":  version.Version,
    }
    
    c.JSON(200, health)
}
```

### 3. Distributed Tracing
```go
// OpenTelemetry tracing
func (a *Api8) TracingMiddleware() gin.HandlerFunc {
    return otelgin.Middleware("katanam8-api")
}
```

## Future Architecture Enhancements

### 1. Event Sourcing
- **Event Store**: Append-only event log
- **Event Replay**: Rebuild state from events
- **CQRS**: Command Query Responsibility Segregation

### 2. Circuit Breaker Pattern
- **Failure Detection**: Monitor external service failures
- **Fallback Mechanisms**: Graceful degradation
- **Recovery Logic**: Automatic recovery detection

### 3. Service Mesh
- **Istio Integration**: Service-to-service communication
- **Traffic Management**: Load balancing and routing
- **Security**: mTLS and policy enforcement

### 4. Event-Driven Architecture
- **Event Streaming**: Apache Kafka integration
- **Event Sourcing**: Complete audit trail
- **Saga Pattern**: Distributed transaction management

This architecture documentation provides a comprehensive view of the KatanaM8 system design, from high-level components to implementation details, serving as a reference for current understanding and future development efforts.

## Architecture Updates (November 2025)

### Recent Enhancements
1. **✅ AMQP Connection Pool Architecture** - New sophisticated pooling system (5 files, ~53KB)
   - Global pool manager with singleton pattern
   - Consumer health tracking (MessageCount, ErrorCount, RestartCount)
   - Auto-reconnect with context management
   - Configurable pool parameters (max/min connections, health check period)

2. **✅ Manual Message Acknowledgment** - Reliable message processing (Added Nov 12, 2025)
   - At-least-once delivery guarantee via manual ACK/NACK
   - Delivery tag tracking through scan lifecycle
   - Automatic requeue on failure (requeue=true)
   - Dead Letter Queue support for permanent failures (requeue=false)
   - Integration with orchestrator and controller layers

3. **✅ Enhanced Error Recovery** - Defer functions with state tracking
   - Panic recovery in scan operations
   - State management (scanCompleted, scanFailed)
   - Proper cleanup and notification on failures

4. **✅ Kubernetes-Ready** - Health and readiness probes
   - `/health` - Liveness probe
   - `/ready` - Readiness probe (checks DB and RabbitMQ)

5. **✅ Graceful Lifecycle Management**
   - Signal handling (SIGINT, SIGTERM)
   - Proper resource cleanup on shutdown
   - File permissions (umask 0027)

### Current Package Structure (13 Packages)
- `cmd/` - CLI (191 LOC)
- `api8/` - REST API with health probes
- `controller8/` - Business logic (574 LOC - needs refactoring)
- `orchestrator8/` - Message orchestration
- **`amqpM8/`** - ✅ NEW: Connection pooling (5 files, ~53KB)
- `db8/` - Database operations (needs connection pooling)
- `model8/` - Data models (11 files)
- `notification8/` - Notifications via RabbitMQ
- `log8/` - Structured logging with rotation
- `configparser/` - YAML config with hot-reload
- **`cleanup8/`** - ✅ NEW: File cleanup utilities
- `utils/` - Helper functions

### Architectural Strengths
- ✅ Interface-driven design (~10 interfaces, ~140 methods)
- ✅ Connection pooling for AMQP
- ✅ Proper error handling and recovery
- ✅ Health monitoring and observability hooks
- ✅ Modular package structure

### Areas for Future Enhancement
- 🔴 Database connection pooling (similar to AMQP)
- 🔴 Worker pool pattern for bounded goroutine concurrency
- 🔴 Authentication/authorization layer
- 🔴 Rate limiting middleware
- 🔴 Prometheus metrics integration
- 🔴 Circuit breaker pattern for external services

### Production Readiness Status
- **Architecture**: ✅ Solid (60-70% production-ready)
- **Scalability**: 🟡 Good foundation, needs DB pooling and worker pools
- **Observability**: 🟡 Good logging, needs metrics
- **Resilience**: ✅ Good (panic recovery, health checks, graceful shutdown)