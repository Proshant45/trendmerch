package server

import (
	"net/http"

	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"trendmerch-api/internal/admin"
	"trendmerch-api/internal/auth"
)

func (s *Server) RegisterRoutes() http.Handler {
	r := gin.Default()
	r.Use(sentrygin.New(sentrygin.Options{Repanic: true}))
	r.Use(sentryMetrics())

	r.Use(requestID())

	r.Use(cors.New(cors.Config{
		AllowOrigins:     s.corsOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type", "Idempotency-Key", "X-Request-ID"},
		ExposeHeaders:    []string{"X-Request-ID"},
		AllowCredentials: true,
	}))

	r.GET("/", s.HelloWorldHandler)

	r.GET("/health", s.healthHandler)

	v1 := r.Group("/v1")
	if s.courierHandler != nil {
		v1.POST("/webhooks/couriers/pathao", s.courierHandler.Webhook)
	}

	// Public Catalog
	v1.GET("/categories", s.catalogHandler.ListPublicCategories)
	v1.GET("/products", s.catalogHandler.ListPublicProducts)
	v1.GET("/products/:slug", s.catalogHandler.GetPublicProductBySlug)
	v1.GET("/drops/current", s.dropsHandler.GetCurrentPublicDrop)
	v1.GET("/drops/:slug", s.dropsHandler.GetPublicDropBySlug)
	v1.GET("/hero-slides", s.catalogHandler.ListPublicHeroSlides)
	v1.GET("/homepage", s.catalogHandler.GetPublicHomepage)
	v1.GET("/collections/:slug", s.catalogHandler.GetPublicStorefrontCollection)
	v1.GET("/seo/index", s.seoHandler.Index)
	v1.GET("/manual-payment-methods", s.documentsHandler.ListPublicManualPaymentMethods)
	v1.GET("/storefront/configuration", s.siteopsHandler.StorefrontConfiguration)
	v1.GET("/search/suggestions", s.siteopsHandler.SearchSuggestions)
	v1.GET("/search/popular", s.siteopsHandler.PopularSearches)
	v1.POST("/search/events", s.siteopsHandler.RecordSearchEvent)
	v1.POST("/email-subscriptions", s.siteopsHandler.Subscribe)
	v1.POST("/email-subscriptions/unsubscribe/:token", s.siteopsHandler.Unsubscribe)
	v1.POST("/support-requests", s.siteopsHandler.CreateSupport)
	v1.GET("/orders/view/:id", s.ordersHandler.GetGuestOrder)
	v1.GET("/orders/track", s.ordersHandler.TrackOrder)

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
	authRoutes.GET("/customer/capabilities", s.customerHandler.AuthCapabilities)
	authRoutes.POST("/customer/request-otp", s.customerHandler.RequestOTP)
	authRoutes.POST("/customer/verify-otp", s.customerHandler.VerifyOTP)
	authRoutes.POST("/customer/register", s.customerHandler.Register)
	authRoutes.POST("/customer/register/verify", s.customerHandler.VerifyRegistration)
	authRoutes.POST("/customer/register/resend", s.customerHandler.ResendRegistration)
	authRoutes.POST("/customer/login", s.customerHandler.Login)
	authRoutes.POST("/customer/password-reset/request", s.customerHandler.RequestPasswordReset)
	authRoutes.POST("/customer/password-reset/verify", s.customerHandler.VerifyPasswordReset)
	authRoutes.POST("/customer/password-reset/complete", s.customerHandler.CompletePasswordReset)

	// --- Customer Routes (customer JWT required) ---
	customerRoutes := v1.Group("/customer", s.authMiddleware(), auth.RequireType(auth.PrincipalTypeCustomer))
	customerRoutes.GET("/me", s.customerHandler.GetMe)
	customerRoutes.PUT("/me", s.customerHandler.UpdateMe)
	customerRoutes.GET("/me/orders", s.ordersHandler.ListMyOrders)
	customerRoutes.GET("/me/orders/:id", s.ordersHandler.GetMyOrder)
	customerRoutes.GET("/me/orders/:id/payment-attempts", s.ordersHandler.ListMyPaymentAttempts)
	customerRoutes.GET("/me/orders/:id/production-substitutions", s.dropsHandler.ListMyProductionSubstitutions)
	customerRoutes.POST("/me/production-substitutions/:substitutionId/decision", s.dropsHandler.DecideMyProductionSubstitution)
	customerRoutes.POST("/me/orders/:id/cancel", s.ordersHandler.CancelMyOrder)
	customerRoutes.GET("/me/orders/:id/documents", s.documentsHandler.ListCustomerOrderDocuments)
	customerRoutes.GET("/me/documents/:documentID", s.documentsHandler.GetCustomerDocument)
	customerRoutes.GET("/me/documents/:documentID/html", s.documentsHandler.GetCustomerDocumentHTML)
	customerRoutes.GET("/me/documents/:documentID/pdf", s.documentsHandler.GetCustomerDocumentPDF)
	customerRoutes.GET("/me/support-requests", s.siteopsHandler.ListMySupport)
	customerRoutes.GET("/me/support-requests/:id", s.siteopsHandler.GetMySupport)
	customerRoutes.POST("/me/support-requests", s.siteopsHandler.CreateMySupport)

	// Customer Checkout (authenticated)
	v1.POST("/checkout/ready-stock/quote", s.optionalCustomerAuthMiddleware(), s.ordersHandler.QuoteReadyStock)
	v1.POST("/checkout/ready-stock", s.optionalCustomerAuthMiddleware(), s.ordersHandler.CreateReadyStockCheckout)
	v1.POST("/checkout/preorder", s.authMiddleware(), auth.RequireType(auth.PrincipalTypeCustomer), s.ordersHandler.CreatePreorderCheckout)
	v1.POST("/checkout/preorder/quote", s.authMiddleware(), auth.RequireType(auth.PrincipalTypeCustomer), s.ordersHandler.QuotePreorder)
	v1.POST("/customer/me/orders/:id/payment-attempts", s.authMiddleware(), auth.RequireType(auth.PrincipalTypeCustomer), s.ordersHandler.SubmitPaymentAttempt)

	// --- Admin Routes (admin JWT required) ---
	adminRoutes := v1.Group("/admin", s.authMiddleware(), auth.RequireType(auth.PrincipalTypeAdmin))
	adminRoutes.GET("/me", s.adminHandler.Me)
	adminRoutes.GET("/dashboard", s.dashboardHandler.Get)
	businessProfileRoutes := adminRoutes.Group("/business-profile", auth.RequireRoles(admin.UserRoleAdmin))
	businessProfileRoutes.GET("", s.documentsHandler.GetBusinessProfile)
	businessProfileRoutes.PUT("", s.documentsHandler.UpdateBusinessProfile)
	businessProfileRoutes.GET("/social-links", s.siteopsHandler.ListSocialLinks)
	businessProfileRoutes.POST("/social-links", s.siteopsHandler.CreateSocialLink)
	businessProfileRoutes.PUT("/social-links/order", s.siteopsHandler.ReorderSocialLinks)
	businessProfileRoutes.PUT("/social-links/:id", s.siteopsHandler.UpdateSocialLink)
	businessProfileRoutes.DELETE("/social-links/:id", s.siteopsHandler.DeleteSocialLink)
	manualPaymentRoutes := adminRoutes.Group("/manual-payment-methods", auth.RequireRoles(admin.UserRoleAdmin))
	manualPaymentRoutes.GET("", s.documentsHandler.ListAdminManualPaymentMethods)
	manualPaymentRoutes.PUT("", s.documentsHandler.UpdateManualPaymentMethods)
	announcementRoutes := adminRoutes.Group("/storefront-announcements", s.adminHandler.RequirePermission(admin.PermissionPromotionsManage))
	announcementRoutes.GET("", s.siteopsHandler.ListAnnouncements)
	announcementRoutes.POST("", s.siteopsHandler.CreateAnnouncement)
	announcementRoutes.PUT("/order", s.siteopsHandler.ReorderAnnouncements)
	announcementRoutes.PUT("/:id", s.siteopsHandler.UpdateAnnouncement)
	announcementRoutes.DELETE("/:id", s.siteopsHandler.DeleteAnnouncement)
	subscriberRoutes := adminRoutes.Group("/email-subscriptions", s.adminHandler.RequirePermission(admin.PermissionSubscribersManage))
	subscriberRoutes.GET("", s.siteopsHandler.ListSubscriptions)
	subscriberRoutes.GET("/export", s.siteopsHandler.ExportSubscriptions)
	subscriberRoutes.POST("/:id/unsubscribe", s.siteopsHandler.AdminUnsubscribe)
	subscriberRoutes.POST("/:id/reactivate", s.siteopsHandler.AdminReactivate)
	supportRoutes := adminRoutes.Group("/support-requests", s.adminHandler.RequirePermission(admin.PermissionSupportManage))
	supportRoutes.GET("", s.siteopsHandler.ListSupport)
	supportRoutes.GET("/:id", s.siteopsHandler.GetSupport)
	supportRoutes.PUT("/:id", s.siteopsHandler.UpdateSupport)
	supportRoutes.POST("/:id/entries", s.siteopsHandler.AddSupportEntry)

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
	catalogAdmin := adminRoutes.Group("", s.adminHandler.RequirePermission(admin.PermissionCatalogManage))
	catalogAdmin.POST("/categories", s.catalogHandler.CreateCategory)
	catalogAdmin.GET("/categories", s.catalogHandler.ListCategories)
	catalogAdmin.GET("/categories/:id", s.catalogHandler.GetCategory)
	catalogAdmin.PUT("/categories/:id", s.catalogHandler.UpdateCategory)
	catalogAdmin.DELETE("/categories/:id", s.catalogHandler.DeleteCategory)
	catalogAdmin.POST("/categories/:id/image/upload-url", s.catalogHandler.CreateCategoryImageUploadURL)
	catalogAdmin.PUT("/categories/:id/image", s.catalogHandler.SetCategoryImage)
	catalogAdmin.DELETE("/categories/:id/image", s.catalogHandler.DeleteCategoryImage)

	// Catalog Products
	catalogAdmin.POST("/products", s.catalogHandler.CreateProduct)
	catalogAdmin.GET("/products", s.catalogHandler.ListProducts)
	catalogAdmin.GET("/products/:id", s.catalogHandler.GetProduct)
	catalogAdmin.PUT("/products/:id", s.catalogHandler.UpdateProduct)
	catalogAdmin.PUT("/products/:id/selling-mode", s.catalogHandler.SetProductSellingMode)
	catalogAdmin.DELETE("/products/:id", s.catalogHandler.DeleteProduct)
	catalogAdmin.GET("/products/:id/content-sections", s.catalogHandler.ListProductContentSections)
	catalogAdmin.POST("/products/:id/content-sections", s.catalogHandler.CreateProductContentSection)
	catalogAdmin.PUT("/products/:id/content-sections/order", s.catalogHandler.ReorderProductContentSections)
	catalogAdmin.PUT("/product-content-sections/:id", s.catalogHandler.UpdateProductContentSection)
	catalogAdmin.DELETE("/product-content-sections/:id", s.catalogHandler.DeleteProductContentSection)
	catalogAdmin.GET("/products/:id/specifications", s.catalogHandler.ListProductSpecifications)
	catalogAdmin.POST("/products/:id/specifications", s.catalogHandler.CreateProductSpecification)
	catalogAdmin.PUT("/products/:id/specifications/order", s.catalogHandler.ReorderProductSpecifications)
	catalogAdmin.PUT("/product-specifications/:id", s.catalogHandler.UpdateProductSpecification)
	catalogAdmin.DELETE("/product-specifications/:id", s.catalogHandler.DeleteProductSpecification)

	// Catalog Variants
	catalogAdmin.PUT("/products/:id/options", s.catalogHandler.ConfigureProductOptions)
	catalogAdmin.PUT("/products/:id/variants/shipping-weight", s.catalogHandler.UpdateProductVariantsShippingWeight)
	catalogAdmin.PUT("/variants/:id/merchandising", s.catalogHandler.UpdateVariantMerchandising)

	// Catalog Product Images
	catalogAdmin.POST("/products/:id/images/upload-url", s.catalogHandler.CreateImageUploadURL)
	catalogAdmin.POST("/products/:id/images", s.catalogHandler.CreateProductImage)
	catalogAdmin.GET("/products/:id/images", s.catalogHandler.ListProductImages)
	catalogAdmin.PUT("/images/:id", s.catalogHandler.UpdateProductImage)
	catalogAdmin.DELETE("/images/:id", s.catalogHandler.DeleteProductImage)
	catalogAdmin.GET("/inventory/variants", s.inventoryHandler.Variants)
	catalogAdmin.GET("/inventory/movements", s.inventoryHandler.Movements)
	catalogAdmin.GET("/inventory/reservations", s.inventoryHandler.Reservations)

	// Drops
	dropAdmin := adminRoutes.Group("", s.adminHandler.RequirePermission(admin.PermissionDropsManage))
	dropAdmin.POST("/drops", s.dropsHandler.CreateDrop)
	dropAdmin.GET("/drops", s.dropsHandler.ListDrops)
	dropAdmin.GET("/drops/:id", s.dropsHandler.GetDrop)
	dropAdmin.PUT("/drops/:id", s.dropsHandler.UpdateDrop)
	dropAdmin.POST("/drops/:id/products", s.dropsHandler.AddDropProduct)
	dropAdmin.GET("/drops/:id/products", s.dropsHandler.ListDropProducts)
	dropAdmin.PUT("/drop-products/:id", s.dropsHandler.UpdateDropProduct)
	dropAdmin.DELETE("/drop-products/:id", s.dropsHandler.RemoveDropProduct)
	dropAdmin.POST("/drop-products/:id/variants", s.dropsHandler.AddDropVariant)
	dropAdmin.GET("/drop-products/:id/variants", s.dropsHandler.ListDropVariants)
	dropAdmin.PUT("/drop-variants/:id", s.dropsHandler.UpdateDropVariant)
	dropAdmin.DELETE("/drop-variants/:id", s.dropsHandler.RemoveDropVariant)
	dropActivation := adminRoutes.Group("", s.adminHandler.RequirePermission(admin.PermissionDropsActivate))
	dropActivation.POST("/drops/:id/schedule", s.dropsHandler.Schedule)
	dropActivation.POST("/drops/:id/open-now", s.dropsHandler.OpenNow)
	adminRoutes.POST("/drops/:id/close-early", s.adminHandler.RequirePermission(admin.PermissionDropsPromiseChange), s.dropsHandler.CloseEarly)
	adminRoutes.POST("/drops/:id/archive", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.Archive)
	adminRoutes.POST("/drops/:id/cancel", s.adminHandler.RequirePermission(admin.PermissionDropsCancel), s.dropsHandler.Cancel)
	adminRoutes.POST("/drops/:id/cancel-production", s.adminHandler.RequirePermission(admin.PermissionDropsCancel), s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.CancelProduction)
	adminRoutes.POST("/drops/:id/products/:productId/restore-ready-stock", s.adminHandler.RequirePermission(admin.PermissionDropsReadyStockRestore), s.dropsHandler.RestoreReadyStock)
	adminRoutes.POST("/drops/:id/revise-terms", s.adminHandler.RequirePermission(admin.PermissionDropsPromiseChange), s.dropsHandler.ReviseTerms)
	adminRoutes.POST("/drops/:id/extend", s.adminHandler.RequirePermission(admin.PermissionDropsPromiseChange), s.dropsHandler.Extend)
	adminRoutes.GET("/drops/:id/reconciliation", s.adminHandler.RequirePermission(admin.PermissionDropsFinalize), s.dropsHandler.Reconciliation)
	adminRoutes.POST("/drops/:id/finalize", s.adminHandler.RequirePermission(admin.PermissionDropsFinalize), s.dropsHandler.Finalize)
	adminRoutes.POST("/drops/:id/finalize-with-minimum-override", s.adminHandler.RequirePermission(admin.PermissionDropsFinalize), s.adminHandler.RequirePermission(admin.PermissionDropsMinimumOverride), s.dropsHandler.FinalizeWithMinimumOverride)
	adminRoutes.GET("/production-plans/:id", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.GetProductionPlan)
	adminRoutes.GET("/drops/:id/production-plan", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.GetActiveProductionPlan)
	adminRoutes.POST("/production-plans/:id/revise", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.ReviseProductionPlan)
	adminRoutes.GET("/production-plans/:id/export.csv", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.ExportProductionPlan)
	adminRoutes.POST("/vendors", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.CreateVendor)
	adminRoutes.GET("/vendors", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.ListVendors)
	adminRoutes.PUT("/vendors/:id", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.UpdateVendor)
	adminRoutes.GET("/production-plans/:id/batches", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.ListProductionBatches)
	adminRoutes.POST("/production-plans/:id/batches", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.CreateProductionBatch)
	adminRoutes.POST("/production-batches/:id/start", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.StartProductionBatch)
	adminRoutes.POST("/production-batches/:id/complete", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.CompleteProductionBatch)
	adminRoutes.POST("/production-batches/:id/fail", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.FailProductionBatch)
	adminRoutes.POST("/production-batches/:id/replacement", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.ReplaceProductionBatch)
	adminRoutes.POST("/production-batches/:id/adjust", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.AdjustProductionBatch)
	adminRoutes.GET("/production-batches/:id", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.GetProductionBatch)
	adminRoutes.GET("/production-batches/:id/export.csv", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.ExportProductionBatch)
	adminRoutes.POST("/production-plan-items/:id/cancel-shortage", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.adminHandler.RequirePermission(admin.PermissionRefundsManage), s.dropsHandler.CancelProductionShortage)
	adminRoutes.POST("/production-allocations/:id/substitutions", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.CreateProductionSubstitution)
	adminRoutes.POST("/production-substitutions/:id/decision", s.adminHandler.RequirePermission(admin.PermissionDropsProductionManage), s.dropsHandler.DecideProductionSubstitution)
	if s.noticesHandler != nil {
		adminRoutes.GET("/customer-notices", s.adminHandler.RequirePermission(admin.PermissionOrdersManage), s.noticesHandler.List)
		adminRoutes.POST("/customer-notices/:id/retry", s.adminHandler.RequirePermission(admin.PermissionOrdersManage), s.noticesHandler.Retry)
	}

	// Orders
	orderAdmin := adminRoutes.Group("", s.adminHandler.RequirePermission(admin.PermissionOrdersManage))
	orderAdmin.POST("/orders", s.ordersHandler.CreateOrder)
	orderAdmin.GET("/orders", s.ordersHandler.ListOrders)
	orderAdmin.GET("/orders/:id", s.ordersHandler.GetOrder)
	orderAdmin.PUT("/orders/:id", s.ordersHandler.UpdateOrder)
	orderAdmin.POST("/orders/:id/confirm", s.ordersHandler.ConfirmReadyStock)
	orderAdmin.POST("/orders/:id/confirm-preorder", s.ordersHandler.ConfirmPreorder)
	orderAdmin.POST("/orders/:id/approve-preorder", s.ordersHandler.ApprovePreorder)
	orderAdmin.POST("/orders/:id/cancel", s.ordersHandler.CancelReadyStock)
	orderAdmin.POST("/orders/:id/dispatch", s.ordersHandler.DispatchReadyStock)
	orderAdmin.POST("/orders/:id/deliver", s.ordersHandler.DeliverReadyStock)
	orderAdmin.POST("/orders/:id/delivery-failed", s.ordersHandler.FailDelivery)
	orderAdmin.POST("/orders/:id/retry-delivery", s.ordersHandler.RetryDelivery)
	if s.courierHandler != nil {
		orderAdmin.GET("/deliveries", s.courierHandler.AdminDeliveries)
		orderAdmin.GET("/deliveries/:deliveryID", s.courierHandler.AdminDeliveryDetail)
		orderAdmin.GET("/orders/:id/delivery", s.courierHandler.AdminDetail)
		orderAdmin.POST("/orders/:id/delivery/quote", s.courierHandler.Quote)
		orderAdmin.POST("/orders/:id/delivery/book", s.courierHandler.Book)
		orderAdmin.POST("/deliveries/:id/resync", s.courierHandler.Resync)
		orderAdmin.GET("/couriers/pathao/stores", s.courierHandler.Stores)
		orderAdmin.GET("/couriers/pathao/cities", s.courierHandler.Cities)
		orderAdmin.GET("/couriers/pathao/cities/:cityID/zones", s.courierHandler.Zones)
		orderAdmin.GET("/couriers/pathao/zones/:zoneID/areas", s.courierHandler.Areas)
	}
	orderAdmin.GET("/orders/:id/returns", s.ordersHandler.ListReturns)
	orderAdmin.POST("/orders/:id/returns", s.ordersHandler.RequestReturn)
	orderAdmin.POST("/returns/:id/inspect", s.ordersHandler.InspectReturn)
	orderAdmin.POST("/returns/:id/exchange", s.ordersHandler.LinkExchange)
	orderAdmin.GET("/orders/:id/documents", s.documentsHandler.ListAdminOrderDocuments)
	orderAdmin.GET("/documents/:documentID", s.documentsHandler.GetAdminDocument)
	orderAdmin.GET("/documents/:documentID/html", s.documentsHandler.GetAdminDocumentHTML)
	orderAdmin.GET("/documents/:documentID/pdf", s.documentsHandler.GetAdminDocumentPDF)
	paymentAdmin := adminRoutes.Group("", s.adminHandler.RequirePermission(admin.PermissionPaymentsManage))
	paymentAdmin.POST("/orders/:id/payments", s.ordersHandler.RecordPayment)
	adminRoutes.POST("/orders/:id/refunds", s.adminHandler.RequirePermission(admin.PermissionRefundsManage), s.ordersHandler.RecordRefund)
	adminRoutes.GET("/refund-obligations", s.adminHandler.RequirePermission(admin.PermissionRefundsManage), s.ordersHandler.ListRefundObligations)
	paymentAdmin.POST("/orders/:id/cod-collections", s.ordersHandler.RecordCODCollection)
	paymentAdmin.POST("/orders/:id/courier-payouts", s.ordersHandler.RecordCourierPayout)
	paymentAdmin.POST("/payment-attempts/:id/verify", s.ordersHandler.VerifyPaymentAttempt)
	paymentAdmin.POST("/payment-attempts/:id/reject", s.ordersHandler.RejectPaymentAttempt)
	paymentAdmin.GET("/payment-attempts", s.ordersHandler.ListPendingPaymentAttempts)
	promotionAdmin := adminRoutes.Group("", s.adminHandler.RequirePermission(admin.PermissionPromotionsManage))
	promotionAdmin.GET("/coupons", s.ordersHandler.ListCoupons)
	promotionAdmin.POST("/coupons", s.ordersHandler.CreateCoupon)
	promotionAdmin.PUT("/coupons/:id", s.ordersHandler.UpdateCoupon)
	promotionAdmin.GET("/products/:id/sales", s.catalogHandler.ListProductSales)
	promotionAdmin.POST("/product-sales", s.catalogHandler.CreateProductSale)
	promotionAdmin.PUT("/product-sales/:id", s.catalogHandler.UpdateProductSale)
	promotionAdmin.DELETE("/product-sales/:id", s.catalogHandler.DeleteProductSale)
	promotionAdmin.GET("/hero-slides", s.catalogHandler.ListHeroSlides)
	promotionAdmin.POST("/hero-slides", s.catalogHandler.CreateHeroSlide)
	promotionAdmin.PUT("/hero-slides/:id", s.catalogHandler.UpdateHeroSlide)
	promotionAdmin.DELETE("/hero-slides/:id", s.catalogHandler.DeleteHeroSlide)
	promotionAdmin.POST("/hero-slides/images/upload-url", s.catalogHandler.CreateHeroSlideImageUploadURL)
	promotionAdmin.GET("/storefront-collections", s.catalogHandler.ListStorefrontCollections)
	promotionAdmin.POST("/storefront-collections", s.catalogHandler.CreateStorefrontCollection)
	promotionAdmin.GET("/storefront-collections/:id", s.catalogHandler.GetStorefrontCollection)
	promotionAdmin.PUT("/storefront-collections/:id", s.catalogHandler.UpdateStorefrontCollection)
	promotionAdmin.DELETE("/storefront-collections/:id", s.catalogHandler.ArchiveStorefrontCollection)
	promotionAdmin.PUT("/storefront-collections/:id/products", s.catalogHandler.ReplaceStorefrontCollectionProducts)
	promotionAdmin.GET("/homepage/sections", s.catalogHandler.ListHomepageSections)
	promotionAdmin.PUT("/homepage/sections/order", s.catalogHandler.ReorderHomepageSections)
	promotionAdmin.PUT("/homepage/sections/:id", s.catalogHandler.UpdateHomepageSection)
	inventoryAdmin := adminRoutes.Group("/inventory", s.adminHandler.RequirePermission(admin.PermissionInventoryAdjust))
	inventoryAdmin.POST("/adjustments", s.inventoryHandler.Adjust)
	inventoryAdmin.GET("/reconciliation", s.inventoryHandler.Reconciliation)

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
	health := s.db.Health()
	status := http.StatusOK
	if health["status"] != "up" {
		status = http.StatusServiceUnavailable
	}
	c.JSON(status, health)
}

func (s *Server) authMiddleware() gin.HandlerFunc {
	return s.jwtAuthMiddleware()
}

func (s *Server) optionalCustomerAuthMiddleware() gin.HandlerFunc {
	return auth.OptionalMiddleware(s.jwtManager, s.authService)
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
