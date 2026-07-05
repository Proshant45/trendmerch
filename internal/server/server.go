package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "github.com/joho/godotenv/autoload"

	"trendmerch-api/internal/auth"
	"trendmerch-api/internal/database"
)

type Server struct {
	port int

	db          database.Service
	authHandler *auth.Handler
	jwtManager  *auth.JWTManager
}

func NewServer() *http.Server {
	port, _ := strconv.Atoi(os.Getenv("PORT"))
	if port == 0 {
		port = 8080
	}

	db := database.New()

	jwtTTL, err := time.ParseDuration(getEnv("JWT_TTL", "24h"))
	if err != nil {
		jwtTTL = 24 * time.Hour
	}
	jwtManager, err := auth.NewJWTManager(os.Getenv("JWT_SECRET"), jwtTTL)
	if err != nil {
		log.Fatalf("configure jwt: %v", err)
	}
	authRepo := auth.NewRepository(db.DB())
	authSvc := auth.NewService(authRepo, jwtManager)

	NewServer := &Server{
		port:        port,
		db:          db,
		authHandler: auth.NewHandler(authSvc),
		jwtManager:  jwtManager,
	}

	// Declare Server config
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", NewServer.port),
		Handler:      NewServer.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
