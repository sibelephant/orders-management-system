FROM golang:1.24.4-alpine AS builder

WORKDIR /app
COPY shared/common ./shared/common
COPY services/stock ./services/stock

WORKDIR /app/services/stock
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o stock ./main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates wget
WORKDIR /root/
COPY --from=builder /app/services/stock/stock .
EXPOSE 8083
CMD ["./stock"]
