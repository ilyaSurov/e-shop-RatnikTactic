package config

import (
	"fmt"
	"os"
	"strings"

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
	// Nuxt dev часто уходит на 3001/3002, если 3000 занят — иначе клиентские $fetch с Origin блокируются.
	viper.SetDefault("CORS_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173,http://localhost:3000,http://127.0.0.1:3000,http://localhost:3001,http://127.0.0.1:3001,http://localhost:3002,http://127.0.0.1:3002,http://26.84.166.84:5173")
	viper.SetDefault("CORS_ALLOW_LAN", true)
	viper.SetDefault("SEED_ADMIN_ON_START", false)

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			panic("cannot load config: " + err.Error())
		}
		fmt.Println("config .env not found, using environment variables/defaults")
	} else {
		fmt.Println("config loaded from", viper.ConfigFileUsed())
	}

	corsOriginsRaw := viper.GetString("CORS_ORIGINS")
	corsOrigins := make([]string, 0)
	for _, origin := range strings.Split(corsOriginsRaw, ",") {
		trimmed := strings.TrimSpace(origin)
		if trimmed != "" {
			corsOrigins = append(corsOrigins, trimmed)
		}
	}
	if len(corsOrigins) == 0 {
		corsOrigins = []string{"http://localhost:5173"}
	}

	cfg := Config{
		DBHost:       viper.GetString("DB_HOST"),
		DBPort:       viper.GetString("DB_PORT"),
		DBUser:       viper.GetString("DB_USER"),
		DBPassword:   viper.GetString("DB_PASSWORD"),
		DBName:       viper.GetString("DB_NAME"),
		RedisAddr:    viper.GetString("REDIS_ADDR"),
		JWTSecret:    viper.GetString("JWT_SECRET"),
		HTTPPort:     viper.GetString("HTTP_PORT"),
		CORSOrigins:  corsOrigins,
		CORSAllowLAN: viper.GetBool("CORS_ALLOW_LAN"),
		UploadRoot:   strings.TrimSpace(viper.GetString("UPLOAD_ROOT")),
		SeedAdmin:    viper.GetBool("SEED_ADMIN_ON_START"),
		AdminEmail:   viper.GetString("ADMIN_EMAIL"),
		AdminPass:    viper.GetString("ADMIN_PASSWORD"),
	}

	Cfg = cfg
	return cfg
}
