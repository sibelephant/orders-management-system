# Orders Management System - Microservices Architecture

A production-ready microservices architecture for order management built with Go and Docker.

## Architecture

```
┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│   Gateway   │────│   Orders    │    │  Payments   │
│   :8080     │    │   :8081     │    │   :8082     │
└─────────────┘    └─────────────┘    └─────────────┘
                           │
                   ┌─────────────┐    ┌─────────────┐
                   │    Stock    │    │   Kitchen   │
                   │   :8083     │    │   :8084     │
                   └─────────────┘    └─────────────┘
```

## Services

- **Gateway** (8080): API Gateway for routing requests
- **Orders** (8081): Order management and business logic
- **Payments** (8082): Payment processing
- **Stock** (8083): Inventory management
- **Kitchen** (8084): Order preparation

## Quick Start

```bash
# Start all services
docker compose up --build

# Check health
curl http://localhost:8080/health
```

## API Endpoints

### Create Order
```bash
curl -X POST http://localhost:8080/api/customers/123/orders \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {"id": "item1", "name": "Pizza", "price": 12.99, "quantity": 2}
    ]
  }'
```

### Get Order
```bash
curl http://localhost:8080/api/orders/{order-id}
```

## Development

Each service can be run independently:

```bash
cd services/orders
go run main.go
```

## Project Structure

```
orders-management-system/
├── services/
│   ├── gateway/           # API Gateway
│   ├── orders/           # Orders Service
│   ├── payments/         # Payments Service
│   ├── stock/           # Stock Service
│   └── kitchen/         # Kitchen Service
├── shared/
│   └── common/          # Shared types and utilities
├── docker-compose.yml   # Container orchestration
└── .env                # Environment configuration
```
