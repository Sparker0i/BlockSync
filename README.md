# TwitterSync - Multi-Account Blocklist Synchronization SaaS

A complete, production-ready SaaS application for synchronizing blocklists across multiple Twitter accounts. Built with Go, Next.js, PostgreSQL, and Redis.

## 🚀 Features

### Core Functionality
- **Multi-Account Management**: Connect and manage multiple Twitter accounts
- **Automated Sync**: Synchronize blocklists across all connected accounts
- **Real-time Updates**: Instant propagation of blocks/unblocks
- **Background Processing**: Queue-based sync system with Redis
- **Rate Limiting**: Built-in protection against API abuse

### Subscription Tiers
- **Free**: 2 accounts, daily sync, 10 blocks/month (unblocks free), basic support
- **Pro**: 50 accounts, hourly sync, 5k blocks/month (unblocks free), priority support  
- **Enterprise**: Unlimited accounts, real-time sync, 50k blocks/month (unblocks free), API access

### Usage Limits & Monitoring
- **Monthly Block Limits**: Only blocks count toward limits - unblocks are completely free!
- **External Unblock Detection**: Automatically detects unblocks made directly on Twitter
- **Usage Dashboard**: Real-time monitoring with separate tracking of blocks vs unblocks
- **Smart Notifications**: Alerts when approaching block limits (unblocks unlimited)
- **Automatic Reset**: Block limits reset on the 1st of each month
- **Upgrade Prompts**: Contextual upgrade suggestions based on block usage

### Technical Features
- JWT authentication with refresh tokens
- Twitter OAuth 2.0 integration
- Stripe payment processing with webhooks
- Monthly usage tracking with PostgreSQL (blocks vs unblocks)
- External unblock detection via Twitter API synchronization
- Background job system for Twitter API sync
- Containerized deployment with Docker
- Comprehensive error handling and logging
- Health checks and monitoring endpoints

## 🏗️ Architecture

```
keypress/
├── backend/                 # Go API Server
│   ├── cmd/
│   │   ├── server/         # Main application
│   │   └── migrate/        # Database migrations
│   ├── internal/
│   │   ├── auth/           # JWT & password handling
│   │   ├── config/         # Configuration management
│   │   ├── database/       # Database layer
│   │   ├── handlers/       # HTTP handlers
│   │   ├── middleware/     # HTTP middleware
│   │   ├── models/         # Data models
│   │   ├── router/         # Route definitions
│   │   ├── services/       # Business logic
│   │   └── workers/        # Background jobs
│   ├── Dockerfile
│   └── go.mod
├── frontend/               # Next.js Application
│   ├── src/
│   │   ├── app/            # App Router pages
│   │   ├── components/     # Reusable components
│   │   ├── contexts/       # React contexts
│   │   └── lib/            # Utilities & API client
│   ├── Dockerfile
│   └── package.json
├── docker-compose.yml      # Development setup
├── Makefile               # Development commands
└── README.md
```

## 🛠️ Tech Stack

### Backend
- **Framework**: Go 1.21 with Gin
- **Database**: PostgreSQL 15 with GORM ORM
- **Cache/Queue**: Redis 7
- **Authentication**: JWT tokens
- **OAuth**: Twitter OAuth 2.0
- **Payments**: Stripe with webhooks
- **Containerization**: Docker

### Frontend
- **Framework**: Next.js 14 with TypeScript
- **Styling**: Tailwind CSS
- **UI Components**: Headless UI
- **State Management**: React Context
- **HTTP Client**: Axios
- **Payments**: Stripe Elements

### Infrastructure
- **Containerization**: Docker & Docker Compose
- **Database**: PostgreSQL with connection pooling
- **Caching**: Redis for sessions and job queues
- **Monitoring**: Health check endpoints
- **Logging**: Structured logging with logrus

## 🚀 Quick Start

### Prerequisites
- Docker and Docker Compose
- Go 1.21+ (for local development)
- Node.js 18+ (for local development)
- Twitter Developer Account
- Stripe Account

### 1. Setup Environment

```bash
# Clone the repository
git clone <repository-url>
cd keypress

# Setup environment files
make setup
```

### 2. Configure API Keys

Edit the created `.env` files with your API keys:

```bash
# Twitter Developer Portal
TWITTER_CLIENT_ID=your_twitter_client_id
TWITTER_CLIENT_SECRET=your_twitter_client_secret

# Stripe Dashboard
STRIPE_SECRET_KEY=sk_test_...
STRIPE_WEBHOOK_SECRET=whsec_...
NEXT_PUBLIC_STRIPE_PUBLISHABLE_KEY=pk_test_...

# Generate a secure JWT secret
JWT_SECRET=your-super-secure-jwt-secret
```

### 3. Start Development Environment

```bash
# Start all services with Docker
make docker-up

# Or start individual services
make dev            # Start DB and Redis only
make dev-backend    # Start Go backend
make dev-frontend   # Start Next.js frontend
```

### 4. Run Database Migrations

```bash
make migrate
```

### 5. Access the Application

- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080
- **Health Check**: http://localhost:8080/health

## 📚 API Documentation

### Authentication Endpoints
- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/refresh` - Token refresh

### Twitter Integration
- `GET /api/v1/twitter/auth-url` - Get OAuth URL
- `POST /api/v1/twitter/callback` - OAuth callback
- `GET /api/v1/twitter/accounts` - List connected accounts
- `PUT /api/v1/twitter/accounts/:id` - Update account settings
- `DELETE /api/v1/twitter/accounts/:id` - Disconnect account
- `POST /api/v1/twitter/sync` - Trigger manual sync

### Billing & Subscriptions
- `GET /api/v1/subscription/plans` - List pricing plans
- `POST /api/v1/billing/checkout` - Create checkout session
- `POST /api/v1/webhooks/stripe` - Stripe webhook handler

### Usage & Analytics
- `GET /api/v1/usage/stats` - Get current month usage statistics (blocks vs unblocks)
- `GET /api/v1/usage/history` - Get usage history (last 12 months)
- `GET /api/v1/usage/limits` - Check current block limits and remaining quota
- `POST /api/v1/twitter/sync-external` - Trigger external unblock detection sync

### Health & Monitoring
- `GET /health` - Application health status
- `GET /ready` - Readiness probe
- `GET /live` - Liveness probe

## 🔧 Development Commands

```bash
# View all available commands
make help

# Development
make dev            # Start development environment
make dev-backend    # Run backend locally
make dev-frontend   # Run frontend locally

# Docker operations
make docker-up      # Start all services
make docker-down    # Stop all services
make logs           # View all logs

# Database
make migrate        # Run migrations
make backup-db      # Backup database

# Code quality
make lint          # Run linters
make test          # Run tests

# Cleanup
make clean         # Remove containers and volumes
```

## 🚀 Production Deployment

### Environment Variables

Ensure all required environment variables are set in production:

```bash
# Database
DB_HOST=your-postgres-host
DB_PASSWORD=secure-password

# Redis
REDIS_URL=redis://your-redis-host:6379

# Security
JWT_SECRET=very-secure-random-string
GIN_MODE=release

# APIs
TWITTER_CLIENT_ID=prod_client_id
TWITTER_CLIENT_SECRET=prod_client_secret
STRIPE_SECRET_KEY=sk_live_...

# URLs
FRONTEND_URL=https://yourdomain.com
TWITTER_REDIRECT_URL=https://yourdomain.com/auth/twitter/callback
```

### Docker Deployment

```bash
# Build production images
docker-compose build

# Start production services
docker-compose up -d

# Scale workers
docker-compose up -d --scale backend=3
```

### Health Monitoring

The application includes comprehensive health checks:

- `/health` - Overall application health
- `/ready` - Kubernetes readiness probe
- `/live` - Kubernetes liveness probe

## 🔒 Security Features

- **Authentication**: JWT tokens with secure refresh mechanism
- **Authorization**: Route-based access control
- **Rate Limiting**: Per-user and per-IP rate limiting
- **Input Validation**: Comprehensive request validation
- **SQL Injection Protection**: Parameterized queries with GORM
- **CORS Configuration**: Properly configured cross-origin requests
- **Webhook Verification**: Stripe webhook signature verification

## 📊 Monitoring & Logging

- **Structured Logging**: JSON logs with contextual information
- **Error Tracking**: Comprehensive error handling and reporting
- **Performance Metrics**: Request timing and queue metrics
- **Health Checks**: Multiple health endpoints for monitoring

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/amazing-feature`
3. Commit changes: `git commit -m 'Add amazing feature'`
4. Push to branch: `git push origin feature/amazing-feature`
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🆘 Support

For support and questions:
- Create an issue in this repository
- Check the documentation
- Review the FAQ section

---

**Built with ❤️ for the Twitter community**