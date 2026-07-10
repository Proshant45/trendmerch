package server

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"trendmerch-api/internal/admin"
	"trendmerch-api/internal/auth"
)

func (s *Server) RegisterRoutes() http.Handler {
	r := gin.Default()

	r.Use(requestID())

	r.Use(cors.New(cors.Config{
		AllowOrigins:     s.corsOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		ExposeHeaders:    []string{"X-Request-ID"},
		AllowCredentials: true,
	}))

	r.GET("/", s.HelloWorldHandler)

	r.GET("/health", s.healthHandler)

	v1 := r.Group("/v1")

	// Public Catalog
	v1.GET("/categories", s.catalogHandler.ListPublicCategories)
	v1.GET("/products", s.catalogHandler.ListPublicProducts)
	v1.GET("/products/:slug", s.catalogHandler.GetPublicProductBySlug)

	// Public Reviews
	v1.GET("/service-reviews", s.reviewsHandler.ListPublicServiceReviews)
	v1.GET("/product-reviews/:id", s.reviewsHandler.ListProductReviews)
	v1.POST("/service-reviews", s.authMiddleware(), auth.RequireType(auth.PrincipalTypeCustomer), s.reviewsHandler.CreateServiceReview)
	v1.POST("/product-reviews/:id", s.authMiddleware(), auth.RequireType(auth.PrincipalTypeCustomer), s.reviewsHandler.CreateProductReview)

	// --- Auth (no JWT required) ---

	// Admin login
	authRoutes := v1.Group("/auth")
	authRoutes.POST("/login", s.authHandler.Login)

	// Customer OTP auth
	authRoutes.POST("/customer/request-otp", s.customerHandler.RequestOTP)
	authRoutes.POST("/customer/verify-otp", s.customerHandler.VerifyOTP)

	// --- Customer Routes (customer JWT required) ---
	customerRoutes := v1.Group("/customer", s.authMiddleware(), auth.RequireType(auth.PrincipalTypeCustomer))
	customerRoutes.GET("/me", s.customerHandler.GetMe)
	customerRoutes.PUT("/me", s.customerHandler.UpdateMe)
	customerRoutes.GET("/me/orders", s.ordersHandler.ListMyOrders)

	// Customer Checkout (authenticated)
	v1.POST("/checkout/ready-stock", s.authMiddleware(), auth.RequireType(auth.PrincipalTypeCustomer), s.ordersHandler.CreateReadyStockCheckout)

	// --- Admin Routes (admin JWT required) ---
	adminRoutes := v1.Group("/admin", s.authMiddleware(), auth.RequireType(auth.PrincipalTypeAdmin))
	adminRoutes.GET("/me", s.adminHandler.Me)

	// Admin Users
	adminUserRoutes := adminRoutes.Group("/users", auth.RequireRoles(admin.UserRoleAdmin))
	adminUserRoutes.POST("", s.adminHandler.CreateUser)
	adminUserRoutes.GET("", s.adminHandler.ListUsers)
	adminUserRoutes.GET("/:id", s.adminHandler.GetUser)
	adminUserRoutes.PUT("/:id", s.adminHandler.UpdateUser)
	adminUserRoutes.PUT("/:id/password", s.adminHandler.UpdateUserPassword)
	adminUserRoutes.DELETE("/:id", s.adminHandler.DeleteUser)

	// Admin Customers
	adminRoutes.GET("/customers", s.customerHandler.ListCustomers)
	adminRoutes.GET("/customers/:id", s.customerHandler.GetCustomer)
	adminRoutes.PUT("/customers/:id", s.customerHandler.UpdateCustomer)
	adminRoutes.DELETE("/customers/:id", s.customerHandler.DeleteCustomer)

	// Catalog Categories
	adminRoutes.POST("/categories", s.catalogHandler.CreateCategory)
	adminRoutes.GET("/categories", s.catalogHandler.ListCategories)
	adminRoutes.GET("/categories/:id", s.catalogHandler.GetCategory)
	adminRoutes.PUT("/categories/:id", s.catalogHandler.UpdateCategory)
	adminRoutes.DELETE("/categories/:id", s.catalogHandler.DeleteCategory)

	// Catalog Products
	adminRoutes.POST("/products", s.catalogHandler.CreateProduct)
	adminRoutes.GET("/products", s.catalogHandler.ListProducts)
	adminRoutes.GET("/products/:id", s.catalogHandler.GetProduct)
	adminRoutes.PUT("/products/:id", s.catalogHandler.UpdateProduct)
	adminRoutes.DELETE("/products/:id", s.catalogHandler.DeleteProduct)

	// Catalog Variants
	adminRoutes.POST("/products/:id/variants", s.catalogHandler.CreateVariant)
	adminRoutes.GET("/products/:id/variants", s.catalogHandler.ListVariants)
	adminRoutes.PUT("/variants/:id", s.catalogHandler.UpdateVariant)
	adminRoutes.DELETE("/variants/:id", s.catalogHandler.DeleteVariant)

	// Catalog Product Images
	adminRoutes.POST("/products/:id/images/upload-url", s.catalogHandler.CreateImageUploadURL)
	adminRoutes.POST("/products/:id/images", s.catalogHandler.CreateProductImage)
	adminRoutes.GET("/products/:id/images", s.catalogHandler.ListProductImages)
	adminRoutes.PUT("/images/:id", s.catalogHandler.UpdateProductImage)
	adminRoutes.DELETE("/images/:id", s.catalogHandler.DeleteProductImage)

	// Drops
	adminRoutes.POST("/drops", s.dropsHandler.CreateDrop)
	adminRoutes.GET("/drops", s.dropsHandler.ListDrops)
	adminRoutes.GET("/drops/:id", s.dropsHandler.GetDrop)
	adminRoutes.PUT("/drops/:id", s.dropsHandler.UpdateDrop)
	adminRoutes.PUT("/drops/:id/status", s.dropsHandler.UpdateDropStatus)
	adminRoutes.POST("/drops/:id/products", s.dropsHandler.AddDropProduct)
	adminRoutes.GET("/drops/:id/products", s.dropsHandler.ListDropProducts)
	adminRoutes.PUT("/drop-products/:id", s.dropsHandler.UpdateDropProduct)
	adminRoutes.DELETE("/drop-products/:id", s.dropsHandler.RemoveDropProduct)

	// Orders
	adminRoutes.POST("/orders", s.ordersHandler.CreateOrder)
	adminRoutes.GET("/orders", s.ordersHandler.ListOrders)
	adminRoutes.GET("/orders/:id", s.ordersHandler.GetOrder)
	adminRoutes.PUT("/orders/:id", s.ordersHandler.UpdateOrder)
	adminRoutes.PUT("/orders/:id/status", s.ordersHandler.UpdateOrderStatus)
	adminRoutes.PUT("/orders/:id/payment-status", s.ordersHandler.UpdateOrderPaymentStatus)

	// Customer Reviews Moderation
	adminRoutes.GET("/product-reviews", s.reviewsHandler.ListAdminProductReviews)
	adminRoutes.GET("/service-reviews", s.reviewsHandler.ListAdminServiceReviews)
	adminRoutes.PUT("/product-reviews/:id/status", s.reviewsHandler.UpdateProductReviewStatus)
	adminRoutes.PUT("/service-reviews/:id/status", s.reviewsHandler.UpdateServiceReviewStatus)

	return r
}

func (s *Server) HelloWorldHandler(c *gin.Context) {
	resp := make(map[string]string)
	resp["message"] = "Hello World"

	c.JSON(http.StatusOK, resp)
}

func (s *Server) healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, s.db.Health())
}

func (s *Server) authMiddleware() gin.HandlerFunc {
	return s.jwtAuthMiddleware()
}

func (s *Server) jwtAuthMiddleware() gin.HandlerFunc {
	return auth.Middleware(s.jwtManager, s.authService)
}

func requestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-ID")
		if id == "" {
			id = uuid.New().String()
		}
		c.Set("request_id", id)
		c.Header("X-Request-ID", id)
		c.Next()
	}
}
