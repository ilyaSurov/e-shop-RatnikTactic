package main

import (
	"backend/internal/config"
	"backend/internal/handler"
	"backend/internal/middleware"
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

	r.Use(middleware.JWTAuth())

	// теперь все роуты ниже автоматически проверяют JWT:
	r.GET("/protected", func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		role, _ := c.Get("role")
		c.JSON(200, gin.H{
			"message": "you are authorized",
			"user_id": userID,
			"role":    role,
		})
	})

	// 5. Роуты
	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)

	// 6. Запуск
	r.Run(":" + cfg.HTTPPort)
}
