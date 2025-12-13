FROM golang:1.24.4-alpine AS builder

WORKDIR /app
COPY shared/common ./shared/common
COPY services/gateway ./services/gateway

WORKDIR /app/services/gateway
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o gateway ./main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates wget
WORKDIR /root/
COPY --from=builder /app/services/gateway/gateway .
EXPOSE 8080
CMD ["./gateway"]
