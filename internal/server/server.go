package server

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"trendmerch-api/internal/admin"
	"trendmerch-api/internal/auth"
	"trendmerch-api/internal/catalog"
	"trendmerch-api/internal/config"
	"trendmerch-api/internal/customer"
	"trendmerch-api/internal/database"
	"trendmerch-api/internal/drops"
	"trendmerch-api/internal/orders"
	"trendmerch-api/internal/reviews"
)

type Server struct {
	port        int
	corsOrigins []string

	db              database.Service
	authHandler     *auth.Handler
	adminHandler    *admin.Handler
	catalogHandler  *catalog.Handler
	dropsHandler    *drops.Handler
	ordersHandler   *orders.Handler
	customerHandler *customer.Handler
	reviewsHandler  *reviews.Handler
	jwtManager      *auth.JWTManager
	authService     auth.Service
}

func New(cfg config.ServerConfig, db database.Service, authHandler *auth.Handler, adminHandler *admin.Handler, catalogHandler *catalog.Handler, dropsHandler *drops.Handler, ordersHandler *orders.Handler, customerHandler *customer.Handler, reviewsHandler *reviews.Handler, jwtManager *auth.JWTManager, authService auth.Service) (*http.Server, error) {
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
	if jwtManager == nil {
		return nil, errors.New("jwt manager is required")
	}
	if authService == nil {
		return nil, errors.New("auth service is required")
	}

	api := &Server{
		port:            cfg.Port,
		corsOrigins:     cfg.CORSAllowedOrigins,
		db:              db,
		authHandler:     authHandler,
		adminHandler:    adminHandler,
		catalogHandler:  catalogHandler,
		dropsHandler:    dropsHandler,
		ordersHandler:   ordersHandler,
		customerHandler: customerHandler,
		reviewsHandler:  reviewsHandler,
		jwtManager:      jwtManager,
		authService:     authService,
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
