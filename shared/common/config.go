package common

import "os"

type Config struct {
	Port         string
	OrdersURL    string
	PaymentsURL  string
	StockURL     string
	KitchenURL   string
}

func LoadConfig() *Config {
	return &Config{
		Port:         getEnv("PORT", "8080"),
		OrdersURL:    getEnv("ORDERS_URL", "http://orders:8081"),
		PaymentsURL:  getEnv("PAYMENTS_URL", "http://payments:8082"),
		StockURL:     getEnv("STOCK_URL", "http://stock:8083"),
		KitchenURL:   getEnv("KITCHEN_URL", "http://kitchen:8084"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
