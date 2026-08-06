package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"jakombaka/internal/handler"
	"jakombaka/internal/middleware"
	"jakombaka/internal/repository"
	"jakombaka/internal/service"
)

func main() {
	// 1. Load config
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 2. Connect to database
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	// 3. Wire up dependencies (composition root)
	productRepo := repository.NewProductRepository(db)
	productService := service.NewProductService(productRepo)
	productHandler := handler.NewProductHandler(productService)

	cartRepo := repository.NewCartRepository(db)
	cartService := service.NewCartService(cartRepo, productRepo)
	cartHandler := handler.NewCartHandler(cartService)

	orderRepo := repository.NewOrderRepository(db)
	orderService := service.NewOrderService(orderRepo, cartRepo)
	orderHandler := handler.NewOrderHandler(orderService)

	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo)
	authHandler := handler.NewAuthHandler(authService)

	// 4. Set up router and middleware
	r := gin.Default()
	r.Use(middleware.CORS())

	// Public routes
	public := r.Group("/api")
	{
		public.POST("/register", authHandler.Register)
		public.POST("/login", authHandler.Login)

		public.GET("/products", productHandler.ListProducts)
		public.GET("/products/:id", productHandler.GetProduct)
		public.GET("/products/category/:category", productHandler.ListByCategory)
	}

	// Protected routes (require JWT)
	protected := r.Group("/api")
	protected.Use(middleware.AuthRequired())
	{
		protected.POST("/cart", cartHandler.AddItem)
		protected.GET("/cart", cartHandler.GetCart)
		protected.DELETE("/cart/:itemId", cartHandler.RemoveItem)

		protected.POST("/orders", orderHandler.CreateOrder)
		protected.GET("/orders", orderHandler.ListMyOrders)
		protected.GET("/orders/:id", orderHandler.GetOrder)
	}

	// Admin-only routes (managing inventory)
	admin := r.Group("/api/admin")
	admin.Use(middleware.AuthRequired(), middleware.AdminOnly())
	{
		admin.POST("/products", productHandler.CreateProduct)
		admin.PUT("/products/:id", productHandler.UpdateProduct)
		admin.DELETE("/products/:id", productHandler.DeleteProduct)
	}

	// 5. Start  server
	log.Printf("jakombaka server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server failed to start: %v", err)
	}
}