// cmd/api/main.go
package main

import (
	"backend/internal/config"
	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/service"
	"context"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 1. Загрузка конфига
	cfg := config.LoadConfig()

	// 2. Логгер
	logger := middleware.NewZapLogger()
	defer logger.Sync()

	// 3. Подключение к PostgreSQL
	dsn := cfg.DBHost + ":" + cfg.DBPort + " dbname=" + cfg.DBName +
		" user=" + cfg.DBUser + " password=" + cfg.DBPassword +
		" sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.AutoMigrate(
		&model.User{},
		&model.Product{},
		&model.Category{},
		&model.Characteristic{},
		&model.ProductCharacteristic{},
		&model.Image{},
		&model.CartItem{},
		&model.Order{},
		&model.OrderItem{},
	))
	if err != nil {
		logger.Fatal("failed to connect database", zap.Error(err))
	}

	ctx := context.Background()

	// 4. Репозитории
	userRepo := repository.NewUserRepository(db)
	cartRepo := repository.NewCartRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	productRepo := repository.NewProductRepository(db)
	imageRepo := repository.NewImageRepository(db)
	// аналогично можно добавить categoryRepo, characteristicRepo

	// 5. Сервисы
	authService := service.NewAuthService(userRepo)
	cartService := service.NewCartService(cartRepo)
	orderService := service.NewOrderService(orderRepo, cartRepo)
	productService := service.NewProductService(productRepo)
	// imageService можно создать позже, когда storage.LocalStorage будет готов

	// 6. Хендлеры
	authHandler := handler.NewAuthHandler(authService)
	cartHandler := handler.NewCartHandler(cartService)
	orderHandler := handler.NewOrderHandler(orderService)
	productHandler := handler.NewProductHandler(productService)
	// imageHandler := handler.NewImageHandler(imageService)

	// 7. Gin
	r := gin.New()

	// 8. Middleware
	r.Use(middleware.LoggingMiddleware(logger))
	r.Use(middleware.RecoveryMiddleware(logger))
	authMiddleware := middleware.JWTAuth()
	adminMiddleware := middleware.RequireRole(model.RoleAdmin)

	// 9. Роуты
	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)

	// Обычные пользователи
	authorized := r.Group("", authMiddleware)
	{
		// корзина
		authorized.GET("/cart", cartHandler.GetCart)
		authorized.POST("/cart", cartHandler.AddToCart)
		authorized.DELETE("/cart/:product_id", cartHandler.RemoveFromCart)

		// заказы
		authorized.GET("/orders", orderHandler.GetOrders)
		authorized.GET("/orders/:id", orderHandler.GetOrderDetails)

		// продукты (только просмотр)
		authorized.GET("/products", productHandler.GetProducts)
		authorized.GET("/products/:id", productHandler.GetProduct)
	}

	// Админ
	admin := r.Group("", authMiddleware, adminMiddleware)
	{
		// продукты (CRUD)
		admin.POST("/products", productHandler.CreateProduct)
		admin.PUT("/products/:id", productHandler.UpdateProduct)
		admin.DELETE("/products/:id", productHandler.DeleteProduct)

		// галерея продукта (заглушка, если imageService готов)
		// admin.POST("/products/:product_id/images", imageHandler.UploadImage)
		// admin.GET("/products/:product_id/images", imageHandler.GetImagesByProduct)
	}

	// 10. Запуск
	logger.Info("server starting", zap.String("addr", ":"+cfg.HTTPPort))
	r.Run(":" + cfg.HTTPPort)
}
