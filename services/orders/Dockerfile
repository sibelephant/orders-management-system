FROM golang:1.24.4-alpine AS builder

WORKDIR /app
COPY shared/common ./shared/common
COPY services/orders ./services/orders

WORKDIR /app/services/orders
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o orders ./main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates wget
WORKDIR /root/
COPY --from=builder /app/services/orders/orders .
EXPOSE 8081
CMD ["./orders"]
