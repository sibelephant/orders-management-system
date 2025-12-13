FROM golang:1.24.4-alpine AS builder

WORKDIR /app
COPY shared/common ./shared/common
COPY services/kitchen ./services/kitchen

WORKDIR /app/services/kitchen
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o kitchen ./main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates wget
WORKDIR /root/
COPY --from=builder /app/services/kitchen/kitchen .
EXPOSE 8084
CMD ["./kitchen"]
