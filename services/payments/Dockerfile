FROM golang:1.24.4-alpine AS builder

WORKDIR /app
COPY shared/common ./shared/common
COPY services/payments ./services/payments

WORKDIR /app/services/payments
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o payments ./main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates wget
WORKDIR /root/
COPY --from=builder /app/services/payments/payments .
EXPOSE 8082
CMD ["./payments"]
