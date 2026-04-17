package config

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

func LoadConfig() Config {
	viper.SetConfigType("env")
	paths := []string{".env", "../.env", "../../.env", "../../../.env"}
	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			viper.SetConfigFile(path)
			break
		}
	}
	viper.AutomaticEnv() // читает переменные из окружения
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", "5432")
	viper.SetDefault("DB_USER", "user")
	viper.SetDefault("DB_PASSWORD", "password")
	viper.SetDefault("DB_NAME", "ecommerce")
	viper.SetDefault("REDIS_ADDR", "localhost:6379")
	viper.SetDefault("JWT_SECRET", "your_strong_secret_here")
	viper.SetDefault("HTTP_PORT", "8080")
	viper.SetDefault("SEED_ADMIN_ON_START", false)

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			panic("cannot load config: " + err.Error())
		}
		fmt.Println("config .env not found, using environment variables/defaults")
	} else {
		fmt.Println("config loaded from", viper.ConfigFileUsed())
	}

	cfg := Config{
		DBHost:     viper.GetString("DB_HOST"),
		DBPort:     viper.GetString("DB_PORT"),
		DBUser:     viper.GetString("DB_USER"),
		DBPassword: viper.GetString("DB_PASSWORD"),
		DBName:     viper.GetString("DB_NAME"),
		RedisAddr:  viper.GetString("REDIS_ADDR"),
		JWTSecret:  viper.GetString("JWT_SECRET"),
		HTTPPort:   viper.GetString("HTTP_PORT"),
		SeedAdmin:  viper.GetBool("SEED_ADMIN_ON_START"),
		AdminEmail: viper.GetString("ADMIN_EMAIL"),
		AdminPass:  viper.GetString("ADMIN_PASSWORD"),
	}

	Cfg = cfg
	return cfg
}
