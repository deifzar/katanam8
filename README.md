# KatanaM8 - Web Crawling Orchestration Mate

<div align="center">

**Production-grade Go microservice for automated web crawling and security reconnaissance.**

[![Go Version](https://img.shields.io/badge/Go-1.21.5+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![Docker](https://img.shields.io/badge/Docker-Enabled-2496ED?logo=docker)](dockerfile)
[![Status](https://img.shields.io/badge/status-active%20development-yellow)](https://github.com/yourusername/katanam8)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

[Features](#features) • [Quick Start](#quick-start) • [Documentation](#documentation) • [Architecture](#architecture) • [API](#api-reference)

</div>

---

## Overview

KatanaM8 (Web Crawling Orchestration Mate) is a production-grade Go microservice designed for automated web crawling and security reconnaissance. It orchestrates web crawling operations using ProjectDiscovery's Katana library, featuring AMQP connection pooling, RabbitMQ message queuing, and PostgreSQL database persistence for managing crawling tasks and results.

**Built for:**
- Security researchers and penetration testers
- Red teams conducting web reconnaissance
- Bug bounty hunters mapping application attack surfaces
- Security operations teams managing endpoint inventories

### Key Features

- **Advanced Web Crawling**: Powered by ProjectDiscovery's Katana with headless browser support
- **Message-Driven Architecture**: RabbitMQ-based orchestration with manual acknowledgment for reliable processing
- **AMQP Connection Pooling**: Robust connection management with health monitoring and auto-reconnect (5 files, ~53KB)
- **Persistent Storage**: PostgreSQL integration with prepared statements and SQL injection protection
- **Production Ready**: Docker containerization, health checks, graceful shutdown, and panic recovery
- **BurpSuite Integration**: Proxy integration for security testing workflows and sitemap comparison
- **Scalable Architecture**: Interface-based design with dependency injection and ~10 distinct interfaces

---

## Quick Start

### Prerequisites

- **Go** 1.21.5 or higher
- **PostgreSQL** 12+ (for data persistence)
- **RabbitMQ** 3.8+ (for message queuing)
- **Docker** (optional, for containerized deployment)
- **Chromium** (for headless browser crawling)

### Installation

#### Option 1: Build from Source

```bash
# Clone the repository
git clone https://github.com/yourusername/KatanaM8.git
cd KatanaM8

# Install Go dependencies
go mod download

# Build the binary
go build -o katanam8 .

# Run the service
./katanam8 launch --ip 0.0.0.0 --port 8002
```

#### Option 2: Docker

```bash
# Build the Docker image
docker build -f dockerfile -t katanam8:latest .

# Run the container
docker run -d \
  -p 8002:8002 \
  -e DB_HOST=your-db-host \
  -e RABBITMQ_HOST=your-rabbitmq-host \
  --name katanam8 \
  katanam8:latest
```

### Configuration

1. Copy the example configuration:
```bash
cp configs/configuration.yaml.example configs/configuration.yaml
```

2. Edit `configs/configuration.yaml` with your settings:
```yaml
APP_ENV: PROD
LOG_LEVEL: "1"  # 0=debug, 1=info, 2=warn, 3=error

ORCHESTRATORM8:
  Services:
    katanam8: "http://127.0.0.1:8002"
    num8: "http://127.0.0.1:8003"
  Exchanges:
    cptm8: "topic"
    notification: "topic"
  katanam8:
    Queue:
      - "katanam8_consumer"  # Consumer name
      - "katanam8"           # Queue name
      - "false"              # autoACK (false = manual mode, recommended)
    Routing-keys:
      - "cptm8.katanam8.#"

KATANAM8:
  MaxDepth: 10
  Concurrency: 10
  Parallelism: 10
  RateLimit: 150
  Timeout: 15
  Delay: 1
  ExtensionFilter:
    - css
    - jpg
    - jpeg
    - png
    - svg
    - pdf
    - gif
    - woff

Database:
  location: ${DB_HOST}
  port: 5432
  database: cptm8
  username: cpt_dbuser
  password: ${DB_PASSWORD}  # Use environment variables for secrets

RabbitMQ:
  location: ${RABBITMQ_HOST}
  port: 5672
  username: ${RABBITMQ_USER}
  password: ${RABBITMQ_PASS}
  pool:
    max_connections: 10
    min_connections: 2
    health_check_period: 30m
    connection_timeout: 30s
    retry_attempts: 10
    retry_delay: 2s

Discord:
  webhookURL: ${DISCORD_WEBHOOK_URL}
  botToken: ${DISCORD_BOT_TOKEN}
```

3. Set environment variables for sensitive data:
```bash
export DB_HOST="localhost"
export DB_PASSWORD="your-secure-password"
export RABBITMQ_HOST="localhost"
export RABBITMQ_USER="your-rabbitmq-user"
export RABBITMQ_PASS="your-rabbitmq-password"
export DISCORD_WEBHOOK_URL="your-webhook-url"
export DISCORD_BOT_TOKEN="your-bot-token"
```

### Database Setup

```sql
-- Create database
CREATE DATABASE cptm8;

-- Create tables
CREATE TABLE cptm8domain (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE cptm8hostname (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    domain_id UUID REFERENCES cptm8domain(id),
    hostname VARCHAR(255) NOT NULL,
    live BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE cptm8endpoint (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    hostname_id UUID REFERENCES cptm8hostname(id),
    domain_id UUID REFERENCES cptm8domain(id),
    endpoint TEXT NOT NULL,
    method VARCHAR(10) NOT NULL,
    live BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_endpoint_domain ON cptm8endpoint(domain_id);
CREATE INDEX idx_endpoint_hostname ON cptm8endpoint(hostname_id);
CREATE INDEX idx_endpoint_live ON cptm8endpoint(live);
```

---

## Usage

### Basic Workflow

1. **Add a domain to track:**
```bash
curl -X POST http://localhost:8002/domain \
  -H "Content-Type: application/json" \
  -d '{
    "name": "example.com",
    "enabled": true
  }'
```

2. **Crawl all endpoints under a domain:**
```bash
curl "http://localhost:8002/domain/{domain-uuid}/crawl"
```

3. **Crawl specific hostname:**
```bash
curl "http://localhost:8002/hostname/{hostname-uuid}/crawl"
```

4. **Crawl single endpoint:**
```bash
curl "http://localhost:8002/endpoint/{endpoint-uuid}/crawl"
```

5. **Trigger full system scan:**
```bash
curl "http://localhost:8002/scan"
```

### Crawling Modes

#### Manual Mode (Direct API Calls)
```bash
# Crawl specific targets via REST API
curl "http://localhost:8002/domain/{uuid}/crawl"
```
- Direct HTTP API invocation
- Immediate response
- Manual control over crawling operations

#### Orchestrated Mode (Message Queue)
```yaml
# Triggered by RabbitMQ messages
ORCHESTRATORM8:
  katanam8:
    Routing-keys:
      - "cptm8.katanam8.#"
```
- Message-driven execution
- Asynchronous processing
- Automatic retry on failure (manual ACK mode)
- Integration with microservice ecosystem

---

## API Reference

### Crawling Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/scan` | Trigger full system scan (all enabled endpoints) |
| `GET` | `/domain/:id/crawl` | Crawl all endpoints under a specific domain |
| `GET` | `/hostname/:id/crawl` | Crawl all endpoints under a specific hostname |
| `GET` | `/endpoint/:id/crawl` | Crawl a single endpoint by ID |

### Health Check Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/health` | Liveness probe (always 200 OK) |
| `GET` | `/ready` | Readiness probe (checks DB + RabbitMQ) |

**Example Readiness Response:**
```json
{
  "status": "ready",
  "database": "connected",
  "rabbitmq": "connected",
  "timestamp": "2025-11-17T12:34:56Z"
}
```

---

## Architecture

### High-Level Overview

```
┌─────────────┐
│   Client    │───┐
│   (HTTP)    │   │
└─────────────┘   │
                  │    ┌─────────────┐    ┌─────────────┐
┌─────────────┐   ├───▶│ KatanaM8    │───▶│  Database   │
│  RabbitMQ   │   │    │  API (Gin)  │    │ (PostgreSQL)│
│  (Message   │───┘    └─────────────┘    └─────────────┘
│   Queue)    │                 │
└─────────────┘                 │
                 ┌──────────────┼──────────────┐
                 ▼              ▼              ▼
         ┌─────────────┐ ┌─────────────┐ ┌─────────────┐
         │   Katana    │ │  BurpSuite  │ │ Notification│
         │   Crawler   │ │    Proxy    │ │   Service   │
         │ (Headless)  │ │ Integration │ │  (Discord)  │
         └─────────────┘ └─────────────┘ └─────────────┘
```

### Crawling Workflow

**Complete Crawl Pipeline:**

```
1. ENDPOINT RETRIEVAL
   ├─→ Database query (by domain/hostname/endpoint ID)
   └─→ Filter enabled endpoints → Crawl queue

2. CRAWL CONFIGURATION
   ├─→ Load Katana options (MaxDepth, Concurrency, RateLimit)
   ├─→ Configure headless browser settings
   ├─→ Apply extension filters (css, jpg, pdf, etc.)
   └─→ Set up result callbacks

3. WEB CRAWLING
   ├─→ Katana execution (parallel crawling)
   ├─→ JavaScript rendering (headless Chromium)
   ├─→ Automatic form filling
   └─→ Result collection → Deduplication

4. RESULT PROCESSING
   ├─→ URL parsing and parameter extraction
   ├─→ Hash generation for deduplication
   ├─→ BurpSuite sitemap comparison (new endpoints only)
   └─→ Database storage (batch operations)

5. NOTIFICATION & ORCHESTRATION
   ├─→ Send results to BurpSuite proxy
   ├─→ Publish completion message to RabbitMQ
   └─→ Discord notification (optional)

6. MESSAGE ACKNOWLEDGMENT (Manual ACK Mode)
   └─→ Success: ACK message | Failure: NACK + requeue
```

### Package Structure

```
katanam8/
├── cmd/                    # CLI commands (Cobra) - 191 lines
│   ├── root.go            # Base command setup
│   ├── launch.go          # API service launcher
│   └── version.go         # Version information
├── pkg/                    # 13 packages, 4,300+ LOC
│   ├── amqpM8/            # RabbitMQ connection pooling (5 files, ~53KB)
│   ├── api8/              # HTTP API routes and initialization
│   ├── cleanup8/          # Temporary file cleanup utilities
│   ├── configparser/      # Configuration management (Viper + hot-reload)
│   ├── controller8/       # Business logic controllers (574 lines)
│   ├── db8/               # Database access layer (PostgreSQL)
│   ├── log8/              # Structured logging (zerolog + Lumberjack)
│   ├── model8/            # Data models and domain entities (11 files)
│   ├── notification8/     # Notification system (RabbitMQ-based)
│   ├── orchestrator8/     # Service orchestration with manual ACK
│   └── utils/             # Utility functions (jq, deduplication, IP validation)
├── configs/               # Configuration files
├── docs/                  # Comprehensive documentation
└── main.go                # Application entry point
```

### Key Components

- **[API Layer](pkg/api8/)** - Gin-based REST API with health probes
- **[Controllers](pkg/controller8/)** - Business logic (574 lines - needs refactoring)
- **[Database Layer](pkg/db8/)** - PostgreSQL with prepared statements (SQL injection protected)
- **[Message Queue](pkg/amqpM8/)** - RabbitMQ with advanced connection pooling
- **[Orchestrator](pkg/orchestrator8/)** - Service coordination with manual ACK/NACK
- **[Notification Service](pkg/notification8/)** - Multi-channel notifications (Discord, RabbitMQ)
- **[Logging](pkg/log8/)** - Structured logging with rotation and proper file permissions

For detailed architecture documentation, see [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

---

## Advanced Features

### RabbitMQ Integration

**Advanced Connection Pooling (Added November 2025):**
- Configurable pool size (default: 2-10 connections)
- Automatic connection recovery on failures
- Periodic health checks (30-minute intervals)
- Consumer health tracking (MessageCount, ErrorCount, RestartCount)
- Global pool manager with singleton pattern

**Manual Message Acknowledgment (Added November 2025):**
- At-least-once delivery guarantee via manual ACK/NACK
- Delivery tag tracking through scan lifecycle
- Automatic requeue on failure (requeue=true)
- Dead Letter Queue support for permanent failures (requeue=false)
- Integration with orchestrator and controller layers

**Message Flow:**
```
RabbitMQ → Consumer → Extract deliveryTag → HTTP Request
    ↓
LaunchCrawl() → Extract from header → RunKatanamate()
    ↓
Defer ACK/NACK → Success: ACK | Failure: NACK+requeue
```

### Error Handling

**Resilient Design (Added November 2025):**
- Panic recovery with defer blocks and state tracking
- Automatic message requeue on scan failures
- Error notifications via RabbitMQ
- Graceful degradation on tool failures
- File permissions (umask 0027: files 640, dirs 750)

### Concurrent Processing

- Goroutines with WaitGroup synchronization
- 3-at-a-time parallel endpoint processing
- Connection pool with mutex protection
- Consumer context management for cancellation
- Configurable Katana concurrency (default: 10)

---

## Documentation

Comprehensive documentation is available in the [docs/](docs/) directory:

| Document | Description |
|----------|-------------|
| [ARCHITECTURE.md](docs/ARCHITECTURE.md) | Detailed system architecture and component relationships |
| [DEVELOPMENT.md](docs/DEVELOPMENT.md) | Development setup, workflows, and coding standards |
| [SECURITY.md](docs/SECURITY.md) | Security analysis and remediation steps |
| [PERFORMANCE.md](docs/PERFORMANCE.md) | Performance optimization |
| [TODO.md](docs/TODO.md) | Prioritized task list and production readiness roadmap |
| [CODE_REVIEW.md](docs/CODE_REVIEW.md) | Code review checklist |

---

## External Tools

KatanaM8 integrates with industry-standard security tools:

| Tool | Purpose | Integration |
|------|---------|-------------|
| [Katana](https://github.com/projectdiscovery/katana) | Web crawling with headless browser | Core crawling engine |
| [BurpSuite](https://portswigger.net/burp) | Security testing proxy | Sitemap integration via REST API |
| [Chromium](https://www.chromium.org/) | Headless browser | JavaScript execution for crawling |
| [RabbitMQ](https://www.rabbitmq.com/) | Message broker | Service orchestration |
| [PostgreSQL](https://www.postgresql.org/) | Database | Data persistence |

---

## Performance

**Typical Performance Metrics:**

- **Crawl Speed**: Depends on MaxDepth, Concurrency, and target complexity
- **Concurrency**: Up to 10 parallel crawls (configurable)
- **Rate Limiting**: 150 requests/second (configurable)
- **Database Operations**: Prepared statements with connection retry logic
- **AMQP Pooling**: 2-10 connections with health monitoring

**Resource Requirements:**

- **CPU**: 2+ cores recommended
- **Memory**: 2 GB minimum, 4 GB recommended for headless browser
- **Storage**: 10 GB for application + logs + temporary files
- **Network**: Stable internet connection for external API calls

**Katana Configuration:**
- MaxDepth: 10 (default)
- Concurrency: 10 (default)
- Parallelism: 10 (default)
- RateLimit: 150 requests/second
- Timeout: 15 seconds
- Delay: 1 second between requests

---

## Security Considerations

### Current Security Posture (November 2025)

**Strengths:**
- ✅ **SQL Injection**: PROTECTED (parameterized queries throughout)
- ✅ **File Permissions**: PROTECTED (umask 0027, files 640, dirs 750)
- ✅ **Error Handling**: IMPROVED (structured logging, panic recovery)
- ✅ **Connection Security**: AMQP connection pool with health monitoring

**Limitations:**
- ❌ **Authentication**: NOT IMPLEMENTED - No authentication on API endpoints
- ❌ **Authorization**: NOT IMPLEMENTED - No role-based access control
- ❌ **Rate Limiting**: NOT IMPLEMENTED - Vulnerable to abuse
- ⚠️ **Input Validation**: PARTIAL - Basic UUID validation, needs comprehensive middleware

**Security Risk Level**: 🟡 MEDIUM

### Recommendations

1. **Use environment variables** for all secrets (NEVER commit credentials)
2. **Deploy behind API gateway** with authentication (JWT or API keys)
3. **Enable TLS/SSL** for production deployments
4. **Implement rate limiting** to prevent abuse and DoS attacks
5. **Add input validation middleware** for comprehensive protection
6. **Database connection pooling** for resource management

**Production Warning**: This service is **NOT recommended for production deployment** without implementing authentication, authorization, and rate limiting.

See [docs/SECURITY.md](docs/SECURITY.md) for comprehensive security guidelines and remediation steps.

---

## Recent Updates (November 2025)

### Completed Improvements

- ✅ **Manual Message Acknowledgment** - Reliable message processing with ACK/NACK (Nov 12, 2025)
- ✅ **AMQP Connection Pooling** - Health monitoring and auto-reconnect (5 files, ~53KB)
- ✅ **Panic Recovery** - Defer functions with state tracking in scan operations (Nov 7, 2025)
- ✅ **SQL Injection Protection** - Parameterized queries throughout database layer
- ✅ **File Permissions** - Proper umask (0027) with 640/750 permissions
- ✅ **Graceful Shutdown** - Signal handling for SIGINT/SIGTERM
- ✅ **Health Probes** - Kubernetes-ready liveness and readiness endpoints

### Production Readiness Status: ~40%

**Breakdown:**
- **Security**: 50% (good SQL protection, needs auth/rate limiting)
- **Reliability**: 67% (strong AMQP management, good error handling)
- **Performance**: 17% (AMQP pooling done, DB pooling needed)
- **Quality**: 17% (good architecture, 0% test coverage)

**Critical Blockers:**
1. **Testing** - 0% coverage (highest priority)
2. **Authentication/Authorization** - No auth layer exists
3. **Rate Limiting** - Vulnerable to abuse
4. **Database Connection Pooling** - Performance and resource concerns

---

## Contributing

Contributions are welcome! Priority areas include:

1. **Testing Infrastructure** - Currently at 0% coverage (CRITICAL)
2. **Authentication/Authorization** - JWT or API key implementation
3. **Rate Limiting** - Middleware for abuse prevention
4. **Database Connection Pooling** - Performance optimization
5. **Code Refactoring** - Break down large functions (574-line controller)
6. **Documentation** - Inline comments and examples

### How to Contribute

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Follow Go best practices and existing code style
4. Add tests for new functionality (target: >80% coverage)
5. Update documentation as needed
6. Commit your changes (`git commit -m 'Add amazing feature'`)
7. Push to the branch (`git push origin feature/amazing-feature`)
8. Open a Pull Request

See [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) for detailed development guidelines.

---

## Roadmap

### Version 1.x (Current - Active Development)
- [x] Core web crawling functionality with Katana
- [x] PostgreSQL persistence with SQL injection protection
- [x] RabbitMQ message queuing with connection pooling
- [x] Manual message acknowledgment (ACK/NACK)
- [x] Docker containerization
- [x] Health check endpoints
- [x] Panic recovery and graceful shutdown

### Version 2.0 (Planned)
- [ ] JWT-based authentication
- [ ] Rate limiting and request throttling
- [ ] Unit and integration tests (target: 80% coverage)
- [ ] Database connection pooling
- [ ] Kubernetes deployment manifests
- [ ] Prometheus metrics integration
- [ ] Code refactoring (break down 574-line controller)
- [ ] Comprehensive input validation middleware
- [ ] GraphQL API option
- [ ] Web dashboard for visualization

See [docs/TODO.md](docs/TODO.md) for the complete roadmap and known issues.

---

## Troubleshooting

### Common Issues

**1. Database connection failures**
```bash
# Check PostgreSQL is running
systemctl status postgresql

# Verify connection settings in configs/configuration.yaml
# Ensure database and tables are created
psql -h localhost -U cpt_dbuser -d cptm8
```

**2. RabbitMQ connection errors**
```bash
# Check RabbitMQ status
systemctl status rabbitmq-server

# Verify credentials and port in configuration
# Check exchange and queue creation
rabbitmqctl list_queues
```

**3. Manual ACK debugging (Added Nov 2025)**
```bash
# Check application logs for delivery tag tracking
grep "deliveryTag:" log/katanam8.log

# Verify ACK/NACK patterns
grep -E "(ACK|NACK)" log/katanam8.log | tail -20

# Monitor scan completion and acknowledgment
grep -E "(Scan completed|ACK|NACK)" log/katanam8.log | tail -50

# View unacknowledged messages in RabbitMQ
curl -u user:pass http://localhost:15672/api/queues/%2f/katanam8 | jq '.messages_unacknowledged'
```

**4. Katana/Chromium issues**
```bash
# Ensure Chromium is installed (for headless crawling)
which chromium-browser

# Check Katana configuration in configs/configuration.yaml
# Verify extension filters and rate limits
```

**5. Permission errors**
```bash
# Ensure log directory is writable
chmod 755 log/

# Check file permissions for config files
chmod 640 configs/configuration.yaml

# Verify umask is set correctly (0027)
umask
```

---

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

## Acknowledgments

- [ProjectDiscovery Katana](https://github.com/projectdiscovery/katana) for the powerful web crawling engine
- [Gin Web Framework](https://github.com/gin-gonic/gin) for the HTTP router
- [RabbitMQ](https://www.rabbitmq.com/) for reliable message queuing
- [PostgreSQL](https://www.postgresql.org/) for robust data persistence
- [Zerolog](https://github.com/rs/zerolog) for structured logging
- [Cobra](https://github.com/spf13/cobra) for CLI framework
- [Viper](https://github.com/spf13/viper) for configuration management

---

## Contact

For questions, issues, or feature requests, please open an issue on GitHub.

**Project Link:** [https://github.com/yourusername/KatanaM8](https://github.com/yourusername/KatanaM8)

---

<div align="center">

**Built with ❤️ for the security community**

[⬆ Back to Top](#katanam8---web-crawling-orchestration-mate)

</div>
