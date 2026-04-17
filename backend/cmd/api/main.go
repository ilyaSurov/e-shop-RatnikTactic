// cmd/api/main.go
package main

import (
	"backend/internal/config"
	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/service"
	"backend/internal/storage"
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
	dsn := "host=" + cfg.DBHost + " port=" + cfg.DBPort + " dbname=" + cfg.DBName +
		" user=" + cfg.DBUser + " password=" + cfg.DBPassword +
		" sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Fatal("failed to connect database", zap.Error(err))
	}
	if err := db.AutoMigrate(
		&model.User{},
		&model.Product{},
		&model.Category{},
		&model.Characteristic{},
		&model.ProductCharacteristic{},
		&model.Image{},
		&model.CartItem{},
		&model.Favorite{},
		&model.Order{},
		&model.OrderItem{},
		&model.Feedback{},
		&model.Review{},
	); err != nil {
		logger.Fatal("failed to run migrations", zap.Error(err))
	}
	if err := storage.InitUploadsDir(); err != nil {
		logger.Fatal("failed to init uploads dir", zap.Error(err))
	}

	// 4. Репозитории
	userRepo := repository.NewUserRepository(db)
	cartRepo := repository.NewCartRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	productRepo := repository.NewProductRepository(db)
	imageRepo := repository.NewImageRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	characteristicRepo := repository.NewCharacteristicRepository(db)
	favoriteRepo := repository.NewFavoriteRepository(db)
	feedbackRepo := repository.NewFeedbackRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	dashboardRepo := repository.NewDashboardRepository(db)

	// 5. Сервисы
	authService := service.NewAuthService(userRepo)
	userService := service.NewUserService(userRepo)
	cartService := service.NewCartService(cartRepo)
	orderService := service.NewOrderService(orderRepo, cartRepo, productRepo)
	productService := service.NewProductService(productRepo)
	imageService := service.NewImageService(imageRepo)
	categoryService := service.NewCategoryService(categoryRepo)
	characteristicService := service.NewCharacteristicService(characteristicRepo)
	favoriteService := service.NewFavoriteService(favoriteRepo)
	feedbackService := service.NewFeedbackService(feedbackRepo)
	reviewService := service.NewReviewService(reviewRepo)
	dashboardService := service.NewDashboardService(dashboardRepo)

	if cfg.SeedAdmin {
		seeded, err := authService.SeedInitialAdmin(context.Background(), cfg.AdminEmail, cfg.AdminPass)
		if err != nil {
			logger.Fatal("failed to seed initial admin", zap.Error(err))
		}
		if seeded {
			logger.Info("initial admin seeded", zap.String("email", cfg.AdminEmail))
		} else {
			logger.Info("admin seed skipped: admin already exists")
		}
	}

	// 6. Хендлеры
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	cartHandler := handler.NewCartHandler(cartService)
	orderHandler := handler.NewOrderHandler(orderService)
	productHandler := handler.NewProductHandler(productService)
	imageHandler := handler.NewImageHandler(imageService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	characteristicHandler := handler.NewCharacteristicHandler(characteristicService)
	favoriteHandler := handler.NewFavoriteHandler(favoriteService)
	feedbackHandler := handler.NewFeedbackHandler(feedbackService)
	reviewHandler := handler.NewReviewHandler(reviewService)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)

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
	r.POST("/feedback", feedbackHandler.CreateFeedback)
	r.GET("/reviews", reviewHandler.GetPublishedReviews)

	// Обычные пользователи
	authorized := r.Group("", authMiddleware)
	{
		// корзина
		authorized.GET("/cart", cartHandler.GetCart)
		authorized.POST("/cart", cartHandler.AddToCart)
		authorized.DELETE("/cart/:product_id", cartHandler.RemoveFromCart)
		authorized.PATCH("/cart/:product_id", cartHandler.UpdateQuantity)

		// заказы
		authorized.POST("/orders", orderHandler.CreateOrder)
		authorized.GET("/orders", orderHandler.GetOrders)
		authorized.GET("/orders/:id", orderHandler.GetOrderDetails)
		authorized.GET("/profile", userHandler.GetProfile)
		authorized.PUT("/profile", userHandler.UpdateProfile)
		authorized.GET("/favorites", favoriteHandler.GetFavorites)
		authorized.POST("/favorites", favoriteHandler.AddToFavorite)
		authorized.DELETE("/favorites/:product_id", favoriteHandler.RemoveFromFavorite)
		authorized.POST("/reviews", reviewHandler.CreateReview)

		// продукты (только просмотр)
		authorized.GET("/products", productHandler.GetProducts)
		authorized.GET("/products/:id", productHandler.GetProduct)
		authorized.GET("/categories", categoryHandler.GetCategories)
		authorized.GET("/characteristics", characteristicHandler.GetCharacteristics)
	}

	// Админ
	admin := r.Group("", authMiddleware, adminMiddleware)
	{
		// продукты (CRUD)
		admin.POST("/products", productHandler.CreateProduct)
		admin.PUT("/products/:id", productHandler.UpdateProduct)
		admin.DELETE("/products/:id", productHandler.DeleteProduct)

		admin.POST("/product-images/:product_id", imageHandler.UploadImage)
		admin.GET("/product-images/:product_id", imageHandler.GetImagesByProduct)
		admin.POST("/categories", categoryHandler.CreateCategory)
		admin.POST("/characteristics", characteristicHandler.CreateCharacteristic)
		admin.GET("/feedback", feedbackHandler.GetFeedbacks)
		admin.PATCH("/feedback/:id/status", feedbackHandler.SetProcessed)
		admin.GET("/admin/reviews", reviewHandler.GetAllReviews)
		admin.PATCH("/admin/reviews/:id/status", reviewHandler.SetApproved)
		admin.GET("/admin/dashboard/health", dashboardHandler.Health)
	}

	// 10. Запуск
	logger.Info("server starting", zap.String("addr", ":"+cfg.HTTPPort))
	r.Run(":" + cfg.HTTPPort)
}
