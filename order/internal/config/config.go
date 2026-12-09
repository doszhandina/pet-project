package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// структура которая хранить секреты. эти секреты мы можем менять не из кода
type Config struct {
	AppPort string
	//todo добвить поля
}

// загружает секреты из env и кладт в новый Congig
// возвращает ссылку на config
func Load() (*Config, error) {
	//загружает из env секреты ОС
	err := godotenv.Load()
	if err != nil {
		return nil, fmt.Errorf("error Load .env: %w", err)
	}
	var cfg Config

	cfg.AppPort = os.Getenv("APP_PORT")
	// todo добвить поле

	return &cfg, nil
}
