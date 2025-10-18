# SMS API Service

A comprehensive SMS API service built with Go, featuring user authentication, SMS sending via SMPP, Redis queuing, PostgreSQL database, and Prometheus monitoring.

## Features

- **User Authentication**: Registration and login with JWT tokens
- **SMS Sending**: Queue-based SMS sending via SMPP protocol
- **Database**: PostgreSQL with automatic migrations
- **Caching & Queuing**: Redis for session management and SMS queuing
- **Monitoring**: Prometheus metrics and Grafana dashboards
- **Logging**: Structured logging with Zap
- **API**: RESTful API with Gin framework

## Tech Stack

| Component | Technology |
|-----------|------------|
| HTTP API | Gin |
| Queue | Redis (go-redis) |
| DB | PostgreSQL (pgx) |
| SMPP | go-smpp |
| Logging | Zap |
| Monitoring | Prometheus + Grafana |
| Authentication | JWT |

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.25+ (for local development)
- SMPP provider credentials

### Quick Setup (Recommended)

1. Clone the repository and navigate to the backend directory:
```bash
cd backend
```

2. Run the setup script:
```bash
./setup.sh
```

3. Edit `.env` file with your SMPP provider credentials:
```bash
# Update these values in .env
SMPP_HOST=your-smpp-provider.com
SMPP_PORT=2775
SMPP_USERNAME=your_smpp_username
SMPP_PASSWORD=your_smpp_password
JWT_SECRET=your-super-secret-jwt-key
```

4. Start all services:
```bash
docker compose up -d
```

This will start:
- SMS API service (port 8080)
- PostgreSQL database (port 5432)
- Redis (port 6379)
- Prometheus (port 9091)
- Grafana (port 3000)

5. Test the API:
```bash
./test-api.sh
```

### Manual Setup

1. Copy the environment template:
```bash
cp .env.example .env
```

2. Edit `.env` file with your settings

3. Install dependencies and build:
```bash
go mod tidy
go build -o sms-api main.go
```

4. Start services and test:
```bash
docker compose up -d
curl http://localhost:8080/health
```

### Local Development

1. Install dependencies:
```bash
go mod tidy
```

2. Copy and configure environment variables:
```bash
cp .env.example .env
# Edit .env with your settings
```

3. Start PostgreSQL and Redis locally or use Docker:
```bash
docker run -d --name postgres -e POSTGRES_DB=sms_db -e POSTGRES_USER=sms_user -e POSTGRES_PASSWORD=sms_password -p 5432:5432 postgres:15-alpine
docker run -d --name redis -p 6379:6379 redis:7-alpine
```

4. Run the application:
```bash
go run main.go
```

### Testing with SMPPSim

For local testing without a real SMPP provider:

1. Start SMPPSim:
```bash
docker run -p 2775:2775 fiorix/smppsim
```

2. Update your `.env` file:
```bash
SMPP_HOST=localhost
SMPP_PORT=2775
SMPP_USERNAME=foobar
SMPP_PASSWORD=secret
SMPP_SYSTEM_TYPE=SMS
```

3. Run the application:
```bash
go run main.go
```

## API Endpoints

### Authentication

- `POST /auth/register` - Register a new user
- `POST /auth/login` - Login user
- `POST /api/v1/logout` - Logout user (requires authentication)

### SMS

- `POST /api/v1/sms/send` - Send SMS (requires authentication)
- `GET /api/v1/sms/` - Get SMS list with pagination (requires authentication)

### Health

- `GET /health` - Health check
- `GET /metrics` - Prometheus metrics

## API Usage Examples

### Register User
```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }'
```

### Send SMS
```bash
curl -X POST http://localhost:8080/api/v1/sms/send \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "recipient": "+1234567890",
    "message": "Hello from SMS API!"
  }'
```

### Get SMS List
```bash
curl -X GET "http://localhost:8080/api/v1/sms/?page=1&limit=10" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## Monitoring

### Prometheus
- URL: http://localhost:9091
- Metrics endpoint: http://localhost:8080/metrics

### Grafana
- URL: http://localhost:3000
- Username: admin
- Password: admin

## Configuration

All configuration is done through environment variables. Copy `.env.example` to `.env` and update the values.

### Required Environment Variables

#### Database Configuration
- `DB_HOST`: PostgreSQL host (default: localhost)
- `DB_PORT`: PostgreSQL port (default: 5432)
- `DB_USER`: Database username (default: sms_user)
- `DB_PASSWORD`: Database password (default: sms_password)
- `DB_NAME`: Database name (default: sms_db)
- `DB_SSLMODE`: SSL mode (default: disable)

#### Redis Configuration
- `REDIS_HOST`: Redis host (default: localhost)
- `REDIS_PORT`: Redis port (default: 6379)
- `REDIS_PASSWORD`: Redis password (default: empty)
- `REDIS_DB`: Redis database number (default: 0)

#### SMPP Provider Configuration
- `SMPP_HOST`: SMPP provider host (**REQUIRED**)
- `SMPP_PORT`: SMPP provider port (default: 2775)
- `SMPP_USERNAME`: SMPP username (**REQUIRED**)
- `SMPP_PASSWORD`: SMPP password (**REQUIRED**)
- `SMPP_SYSTEM_TYPE`: SMPP system type (default: SMS)

#### Server Configuration
- `SERVER_PORT`: API server port (default: 8080)
- `SERVER_HOST`: API server host (default: 0.0.0.0)

#### Authentication
- `JWT_SECRET`: JWT signing secret (**REQUIRED**)
- `JWT_EXPIRY`: JWT token expiry (default: 24h)

#### Logging
- `LOG_LEVEL`: Log level (debug, info, warn, error)
- `LOG_FORMAT`: Log format (json, console)

#### Monitoring
- `PROMETHEUS_ENABLED`: Enable Prometheus metrics (default: true)
- `PROMETHEUS_PORT`: Prometheus metrics port (default: 9090)

## Project Structure

```
backend/
├── api/                 # HTTP handlers and routes
├── auth/                # Authentication service
├── config/              # Configuration management
├── database/            # Database connection and migrations
├── logger/              # Logging configuration
├── monitoring/          # Prometheus and Grafana configs
├── models/              # Data models
├── redis/               # Redis client
├── sms/                 # SMS service and SMPP client
├── compose.yaml         # Docker Compose configuration
├── Dockerfile           # Docker configuration
├── go.mod              # Go dependencies
└── main.go             # Application entry point
```

## Development

### Running Tests
```bash
go test ./...
```

### Building
```bash
go build -o sms-api main.go
```

### Docker Build
```bash
docker build -t sms-api .
```

## Production Considerations

1. **Security**: Change default JWT secret and database passwords
2. **SMPP Provider**: Configure real SMPP provider credentials
3. **SSL/TLS**: Enable SSL for database connections in production
4. **Monitoring**: Set up proper alerting rules in Prometheus
5. **Scaling**: Consider horizontal scaling with load balancers
6. **Backup**: Set up database backups and Redis persistence

## License

This project is licensed under the MIT License.
