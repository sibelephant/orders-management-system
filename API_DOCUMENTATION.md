# Unified API Documentation

## Orders Management System - Complete API

The Orders Management System provides a **unified API gateway** that covers all microservices through a single endpoint.

### Access Swagger UI

**http://localhost:8080/swagger/index.html**

---

## 📋 Complete API Coverage

### **🛒 Orders Management**
- `POST /api/customers/{customerID}/orders` - Create a new order
- `GET /api/orders/{id}` - Retrieve an order by ID

### **💳 Payments Processing**  
- `POST /api/payments` - Process payment for an order
- `GET /api/payments/{id}` - Get payment information by ID

### **📦 Stock Management**
- `GET /api/stock/{itemID}` - Get current stock level for an item
- `PUT /api/stock/{itemID}` - Update stock quantity

### **👨‍🍳 Kitchen Operations**
- `POST /api/kitchen/orders` - Send order to kitchen for preparation
- `GET /api/kitchen/status/{orderID}` - Get kitchen order status

### **🏥 Health Check**
- `GET /health` - Check gateway service health

---

## 🚀 Complete Workflow Example

### 1. Create Order
```bash
curl -X POST http://localhost:8080/api/customers/customer123/orders \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {
        "id": "pizza1",
        "name": "Margherita Pizza", 
        "price": 15.99,
        "quantity": 2
      }
    ]
  }'
```

### 2. Process Payment
```bash
curl -X POST http://localhost:8080/api/payments \
  -H "Content-Type: application/json" \
  -d '{
    "order_id": "123e4567-e89b-12d3-a456-426614174000",
    "amount": 31.98
  }'
```

### 3. Check Stock
```bash
curl http://localhost:8080/api/stock/pizza1
```

### 4. Send to Kitchen
```bash
curl -X POST http://localhost:8080/api/kitchen/orders \
  -H "Content-Type: application/json" \
  -d '{
    "order_id": "123e4567-e89b-12d3-a456-426614174000",
    "action": "prepare"
  }'
```

### 5. Check Kitchen Status
```bash
curl http://localhost:8080/api/kitchen/status/123e4567-e89b-12d3-a456-426614174000
```

---

## 📊 Data Models

### Order
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "customer_id": "customer123",
  "items": [
    {
      "id": "pizza1",
      "name": "Margherita Pizza",
      "price": 15.99,
      "quantity": 2
    }
  ],
  "total": 31.98,
  "status": "pending",
  "created_at": "2023-12-13T10:30:00Z"
}
```

### Payment
```json
{
  "id": "pay123",
  "order_id": "123e4567-e89b-12d3-a456-426614174000",
  "amount": 31.98,
  "status": "completed"
}
```

### Stock
```json
{
  "item_id": "pizza1",
  "quantity": 100
}
```

---

## 🏗️ Architecture

**Unified Gateway Pattern**: All requests go through the Gateway service (port 8080) which routes to appropriate microservices:

- **Gateway** → **Orders Service** (8081)
- **Gateway** → **Payments Service** (8082) 
- **Gateway** → **Stock Service** (8083)
- **Gateway** → **Kitchen Service** (8084)

---

## 🔧 Status Codes

- `200` - Success
- `201` - Created
- `400` - Bad Request (invalid JSON, missing fields)
- `404` - Not Found (resource doesn't exist)
- `500` - Internal Server Error

---

## 🎯 Key Features

✅ **Complete Business Flow Coverage**  
✅ **Interactive Swagger Documentation**  
✅ **Unified API Gateway**  
✅ **Microservices Architecture**  
✅ **Docker Containerization**  
✅ **Health Monitoring**  
✅ **Error Handling**  
✅ **Request Validation**
