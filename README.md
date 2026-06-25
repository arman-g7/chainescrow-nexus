# ChainEscrow Nexus

**ChainEscrow Nexus** is a Web3 escrow and token-exchange backend for ERC-20 assets. It combines Solidity smart contracts, a Go event-listener service, PostgreSQL persistence, REST APIs, Telegram notifications, Docker deployment, and Prometheus/Grafana observability into a single GitHub-ready project.

> This repository was reorganized from an early PRA exchange prototype into a cleaner, production-style Web3 backend architecture.

## Repository description

Production-style ERC-20 escrow and token-exchange backend built with Solidity, Go, PostgreSQL, Docker, Prometheus/Grafana, and Telegram alerts.

## Key features

- ERC-20 token contract and escrow contract for token-for-fiat style workflows
- Go backend with modular internal packages
- Blockchain event listener for escrow and token transfer events
- PostgreSQL persistence with GORM models and migrations
- REST API for health checks, trades, transfers, statistics, and Prometheus metrics
- Telegram notification service for important trade events
- Docker Compose setup for backend, PostgreSQL, Prometheus, and Grafana
- CI workflow for Go build and tests

## Architecture

```text
contracts/PRAToken.sol + contracts/PRAEscrow.sol
        │
        ▼
Ethereum / EVM-compatible network
        │ WebSocket logs
        ▼
Go Event Listener ──► Event Handler ──► PostgreSQL
        │                  │
        │                  └──► Telegram Notifications
        ▼
REST API + /metrics ──► Prometheus ──► Grafana
```

## Project structure

```text
chainescrow-nexus/
├── cmd/server/                  # Application entry point
├── internal/
│   ├── api/                     # Gin REST API and Prometheus endpoint
│   ├── config/                  # Environment-based configuration
│   ├── database/                # GORM database connection and models
│   ├── listener/                # EVM WebSocket event listener and handlers
│   └── service/                 # Trading, notification, and metrics services
├── contracts/                   # Solidity ERC-20 and escrow contracts
├── abi/                         # Contract ABI files
├── api/docs/                    # OpenAPI/Swagger documentation
├── monitoring/                  # Prometheus and Grafana configuration
├── scripts/                     # Utility scripts
├── .github/                     # CI and Dependabot configuration
├── .env.example                 # Safe environment template
├── docker-compose.yml
├── Dockerfile
├── Makefile
└── README.md
```

## Getting started

### 1. Clone the repository

```bash
git clone https://github.com/arman-g7/chainescrow-nexus.git
cd chainescrow-nexus
```

### 2. Configure environment variables

```bash
cp .env.example .env
```

Update `.env` with your RPC endpoints, deployed contract addresses, database credentials, and optional Telegram bot settings.

### 3. Run with Docker

```bash
make docker-up
```

The backend will be available at:

- API: `http://localhost:8080`
- Health: `http://localhost:8080/health`
- Metrics: `http://localhost:8080/metrics`
- Prometheus: `http://localhost:9090`
- Grafana: `http://localhost:3000`

### 4. Run locally without Docker

```bash
go mod tidy
go run ./cmd/server
```

## API endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | Service health check |
| GET | `/metrics` | Prometheus metrics |
| GET | `/api/trades` | List escrow trades |
| GET | `/api/trades/:id` | Get trade by trade ID |
| GET | `/api/transfers/:address` | Get token transfers by address |
| GET | `/api/stats` | Get platform statistics |

## Smart contracts

| Contract | Purpose |
|---|---|
| `PRAToken.sol` | ERC-20 token with mint and burn functions |
| `PRAEscrow.sol` | Escrow contract for locking tokens, accepting trades, confirming off-chain payment, releasing tokens, and cancelling pending trades |

## Security notes

- Never commit `.env` or private keys.
- Use a dedicated service wallet with limited funds for backend automation.
- Run contract tests and an audit before mainnet deployment.
- The fiat/IRR payment step is off-chain and must be verified by a trusted payment or admin workflow before token release.

## LinkedIn summary

I built **ChainEscrow Nexus**, a Web3 escrow and token-exchange backend that connects Solidity smart contracts with a Go-based event listener, PostgreSQL persistence, REST APIs, Docker deployment, and monitoring through Prometheus/Grafana. The project demonstrates how an ERC-20 escrow workflow can be structured beyond the smart contract layer, including real-time blockchain event processing, off-chain payment-state tracking, notification handling, and production-style repository organization. Repository: https://github.com/arman-g7/chainescrow-nexus

## License

MIT
