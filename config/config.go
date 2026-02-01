package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Key string

type Config struct {
	TG_API Key
}

func InitConfig() (Config, error) {
	err := godotenv.Load()
	if err != nil {
		return Config{}, err
	}

	return Config{
		TG_API: Key(os.Getenv("TG_API")),
	}, nil

}
