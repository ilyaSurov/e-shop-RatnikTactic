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
	"backend/internal/util"
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 1. Загрузка конфига
	cfg := config.LoadConfig()

	// 2. Логгер
	util.SetJWTSecret(cfg.JWTSecret)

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
		&model.Brand{},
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
		&model.Article{},
	); err != nil {
		logger.Fatal("failed to run migrations", zap.Error(err))
	}
	uploadRoot := cfg.UploadRoot
	if strings.TrimSpace(uploadRoot) == "" {
		wd, errWd := os.Getwd()
		if errWd != nil {
			logger.Fatal("getwd for uploads path", zap.Error(errWd))
		}
		uploadRoot = filepath.Join(wd, "uploads")
	}
	absUploads, errUp := filepath.Abs(uploadRoot)
	if errUp != nil {
		logger.Fatal("resolve uploads path", zap.Error(errUp))
	}
	logger.Info("file uploads root", zap.String("path", absUploads))
	if err := storage.InitUploadsRoot(absUploads); err != nil {
		logger.Fatal("failed to init uploads dir", zap.Error(err))
	}

	// 4. Репозитории
	userRepo := repository.NewUserRepository(db)
	cartRepo := repository.NewCartRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	productRepo := repository.NewProductRepository(db)
	imageRepo := repository.NewImageRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	brandRepo := repository.NewBrandRepository(db)
	characteristicRepo := repository.NewCharacteristicRepository(db)
	productCharacteristicRepo := repository.NewProductCharacteristicRepository(db)
	favoriteRepo := repository.NewFavoriteRepository(db)
	feedbackRepo := repository.NewFeedbackRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	dashboardRepo := repository.NewDashboardRepository(db)
	articleRepo := repository.NewArticleRepository(db)

	// 5. Сервисы
	authService := service.NewAuthService(userRepo)
	userService := service.NewUserService(userRepo)
	cartService := service.NewCartService(cartRepo)
	orderService := service.NewOrderService(orderRepo, cartRepo, productRepo)
	productService := service.NewProductService(productRepo, productCharacteristicRepo)
	imageService := service.NewImageService(imageRepo)
	categoryService := service.NewCategoryService(categoryRepo)
	brandService := service.NewBrandService(brandRepo, productRepo)
	characteristicService := service.NewCharacteristicService(characteristicRepo)
	productCharacteristicService := service.NewProductCharacteristicService(productCharacteristicRepo)
	favoriteService := service.NewFavoriteService(favoriteRepo)
	feedbackService := service.NewFeedbackService(feedbackRepo)
	reviewService := service.NewReviewService(reviewRepo)
	dashboardService := service.NewDashboardService(dashboardRepo)
	articleService := service.NewArticleService(articleRepo)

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
	productHandler := handler.NewProductHandler(productService, brandService, categoryService)
	imageHandler := handler.NewImageHandler(imageService, productService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	brandHandler := handler.NewBrandHandler(brandService)
	characteristicHandler := handler.NewCharacteristicHandler(characteristicService)
	productCharacteristicHandler := handler.NewProductCharacteristicHandler(productCharacteristicService)
	favoriteHandler := handler.NewFavoriteHandler(favoriteService)
	feedbackHandler := handler.NewFeedbackHandler(feedbackService)
	reviewHandler := handler.NewReviewHandler(reviewService)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)
	articleHandler := handler.NewArticleHandler(articleService)

	// 7. Gin
	r := gin.New()

	// 8. Middleware
	r.Use(middleware.CORS(cfg.CORSOrigins, cfg.CORSAllowLAN))
	r.Use(middleware.LoggingMiddleware(logger))
	r.Use(middleware.RecoveryMiddleware(logger))
	authMiddleware := middleware.JWTAuth()
	adminMiddleware := middleware.RequireRole(model.RoleAdmin)

	// 9. Роуты
	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)
	r.POST("/refresh", authHandler.Refresh)
	r.POST("/feedback", feedbackHandler.CreateFeedback)
	r.GET("/reviews", reviewHandler.GetPublishedReviews)
	r.GET("/articles", articleHandler.GetPublishedArticles)
	r.GET("/articles/:id", articleHandler.GetPublishedArticle)
	r.Static("/uploads", storage.UploadsRoot())

	// Витрина: чтение каталога без JWT (порядок маршрутов важен для Gin)
	r.GET("/categories", categoryHandler.GetCategories)
	r.GET("/brands", brandHandler.GetBrands)
	r.GET("/products/:id/characteristics", productCharacteristicHandler.GetByProduct)
	r.GET("/products/:id/images", imageHandler.GetImagesByProduct)
	r.GET("/products/:id", productHandler.GetProduct)
	r.GET("/products", productHandler.GetProducts)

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

		authorized.GET("/characteristics", characteristicHandler.GetCharacteristics)
	}

	// Админ
	admin := r.Group("", authMiddleware, adminMiddleware)
	{
		// продукты (CRUD)
		admin.POST("/products", productHandler.CreateProduct)
		admin.PUT("/products/:id", productHandler.UpdateProduct)
		admin.DELETE("/products/:id", productHandler.DeleteProduct)
		admin.PUT("/products/:id/characteristics", productCharacteristicHandler.ReplaceByProduct)

		admin.POST("/product-images/:product_id", imageHandler.UploadImage)
		admin.GET("/product-images/:product_id", imageHandler.GetImagesByProduct)
		admin.DELETE("/product-images/item/:id", imageHandler.DeleteImage)
		admin.POST("/categories", categoryHandler.CreateCategory)
		admin.PUT("/categories/:id", categoryHandler.UpdateCategory)
		admin.DELETE("/categories/:id", categoryHandler.DeleteCategory)
		admin.POST("/categories/:id/image", categoryHandler.UploadCategoryImage)
		admin.POST("/brands", brandHandler.CreateBrand)
		admin.PUT("/brands/:id", brandHandler.UpdateBrand)
		admin.DELETE("/brands/:id", brandHandler.DeleteBrand)
		admin.POST("/brands/:id/image", brandHandler.UploadBrandImage)
		admin.POST("/characteristics", characteristicHandler.CreateCharacteristic)
		admin.PUT("/characteristics/:id", characteristicHandler.UpdateCharacteristic)
		admin.DELETE("/characteristics/:id", characteristicHandler.DeleteCharacteristic)
		admin.GET("/feedback", feedbackHandler.GetFeedbacks)
		admin.PATCH("/feedback/:id/status", feedbackHandler.SetProcessed)
		admin.GET("/admin/reviews", reviewHandler.GetAllReviews)
		admin.PATCH("/admin/reviews/:id/status", reviewHandler.SetApproved)
		admin.GET("/admin/dashboard/health", dashboardHandler.Health)
		admin.GET("/admin/users", userHandler.GetUsers)
		admin.PATCH("/admin/users/:id/role", userHandler.SetRole)
		admin.DELETE("/admin/users/:id", userHandler.DeleteUser)
		admin.GET("/admin/orders", orderHandler.GetAllOrders)
		admin.GET("/admin/orders/:id", orderHandler.GetAdminOrderDetails)
		admin.PATCH("/admin/orders/:id/status", orderHandler.SetOrderStatus)
		admin.GET("/admin/articles", articleHandler.AdminList)
		admin.POST("/admin/articles", articleHandler.Create)
		admin.POST("/admin/articles/:id/image", articleHandler.UploadArticleImage)
		admin.PUT("/admin/articles/:id", articleHandler.Update)
		admin.DELETE("/admin/articles/:id", articleHandler.Delete)
		admin.PATCH("/admin/articles/:id/published", articleHandler.SetPublished)
	}

	// 10. Запуск (0.0.0.0 — доступ с других машин в LAN / VPN, не только localhost)
	addr := "0.0.0.0:" + cfg.HTTPPort
	logger.Info("server starting", zap.String("addr", addr))
	if err := r.Run(addr); err != nil {
		logger.Fatal("server failed", zap.Error(err))
	}
}
