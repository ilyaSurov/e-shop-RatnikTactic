package config

type Config struct {
	DBHost     string `mapstructure:"DB_HOST"`
	DBPort     string `mapstructure:"DB_PORT"`
	DBUser     string `mapstructure:"DB_USER"`
	DBPassword string `mapstructure:"DB_PASSWORD"`
	DBName     string `mapstructure:"DB_NAME"`
	RedisAddr  string `mapstructure:"REDIS_ADDR"`
	JWTSecret  string `mapstructure:"JWT_SECRET"`
	HTTPPort   string `mapstructure:"HTTP_PORT"`
	SeedAdmin  bool   `mapstructure:"SEED_ADMIN_ON_START"`
	AdminEmail string `mapstructure:"ADMIN_EMAIL"`
	AdminPass  string `mapstructure:"ADMIN_PASSWORD"`
}

// Cfg — глобальный объект конфига (для упрощения)
var Cfg Config
