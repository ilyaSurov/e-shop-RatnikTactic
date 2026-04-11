package main

import (
	"backend/internal/config"
	"backend/internal/handler"
	"backend/internal/repository"
	"backend/internal/service"
	"context"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 1. Загрузка конфига
	cfg := config.LoadConfig()

	// 2. Подключение к PostgreSQL
	dsn := cfg.DBHost + ":" + cfg.DBPort + " dbname=" + cfg.DBName +
		" user=" + cfg.DBUser + " password=" + cfg.DBPassword +
		" sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database: " + err.Error())
	}

	ctx := context.Background()

	// 3. Создание слоёв
	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo)
	authHandler := handler.NewAuthHandler(authService)

	// 4. Gin
	r := gin.Default()

	// 5. Роуты
	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)

	// 6. Запуск
	r.Run(":" + cfg.HTTPPort)
}
