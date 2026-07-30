package server

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"time"

	"trendmerch-api/internal/admin"
	"trendmerch-api/internal/auth"
	"trendmerch-api/internal/catalog"
	"trendmerch-api/internal/config"
	"trendmerch-api/internal/courier"
	"trendmerch-api/internal/customer"
	"trendmerch-api/internal/dashboard"
	"trendmerch-api/internal/database"
	"trendmerch-api/internal/documents"
	"trendmerch-api/internal/drops"
	"trendmerch-api/internal/notices"
	"trendmerch-api/internal/orders"
	"trendmerch-api/internal/reviews"
	"trendmerch-api/internal/seo"
	"trendmerch-api/internal/siteops"
)

type Server struct {
	port        int
	corsOrigins []string

	db               database.Service
	authHandler      *auth.Handler
	adminHandler     *admin.Handler
	catalogHandler   *catalog.Handler
	dropsHandler     *drops.Handler
	ordersHandler    *orders.Handler
	customerHandler  *customer.Handler
	reviewsHandler   *reviews.Handler
	documentsHandler *documents.Handler
	courierHandler   *courier.Handler
	noticesHandler   *notices.AdminHandler
	siteopsHandler   *siteops.Handler
	seoHandler       *seo.Handler
	dashboardHandler *dashboard.Handler
	jwtManager       *auth.JWTManager
	authService      auth.Service
}

func (s *Server) requirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := auth.GetUserID(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		var count int64
		if err := s.db.DB().WithContext(c.Request.Context()).Table("admin_permissions").Where("user_id = ? AND permission = ?", userID, permission).Count(&count).Error; err != nil || count == 0 {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}

func New(cfg config.ServerConfig, db database.Service, authHandler *auth.Handler, adminHandler *admin.Handler, catalogHandler *catalog.Handler, dropsHandler *drops.Handler, ordersHandler *orders.Handler, customerHandler *customer.Handler, reviewsHandler *reviews.Handler, documentsHandler *documents.Handler, courierHandler *courier.Handler, noticesHandler *notices.AdminHandler, jwtManager *auth.JWTManager, authService auth.Service) (*http.Server, error) {
	if cfg.Port <= 0 {
		return nil, fmt.Errorf("server port must be positive: %d", cfg.Port)
	}
	if db == nil {
		return nil, errors.New("database service is required")
	}
	if authHandler == nil {
		return nil, errors.New("auth handler is required")
	}
	if adminHandler == nil {
		return nil, errors.New("admin handler is required")
	}
	if catalogHandler == nil {
		return nil, errors.New("catalog handler is required")
	}
	if dropsHandler == nil {
		return nil, errors.New("drops handler is required")
	}
	if ordersHandler == nil {
		return nil, errors.New("orders handler is required")
	}
	if customerHandler == nil {
		return nil, errors.New("customer handler is required")
	}
	if reviewsHandler == nil {
		return nil, errors.New("reviews handler is required")
	}
	if documentsHandler == nil {
		return nil, errors.New("documents handler is required")
	}
	if jwtManager == nil {
		return nil, errors.New("jwt manager is required")
	}
	if authService == nil {
		return nil, errors.New("auth service is required")
	}

	api := &Server{
		port:             cfg.Port,
		corsOrigins:      cfg.CORSAllowedOrigins,
		db:               db,
		authHandler:      authHandler,
		adminHandler:     adminHandler,
		catalogHandler:   catalogHandler,
		dropsHandler:     dropsHandler,
		ordersHandler:    ordersHandler,
		customerHandler:  customerHandler,
		reviewsHandler:   reviewsHandler,
		documentsHandler: documentsHandler,
		courierHandler:   courierHandler,
		noticesHandler:   noticesHandler,
		siteopsHandler:   siteops.NewHandler(db.DB()),
		seoHandler:       seo.NewHandler(db.DB()),
		dashboardHandler: dashboard.NewHandler(db.DB()),
		jwtManager:       jwtManager,
		authService:      authService,
	}

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", api.port),
		Handler:      api.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server, nil
}
