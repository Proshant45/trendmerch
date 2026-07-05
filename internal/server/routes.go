package server

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"trendmerch-api/internal/auth"
)

func (s *Server) RegisterRoutes() http.Handler {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"}, // Add your frontend URL
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true, // Enable cookies/auth
	}))

	r.GET("/", s.HelloWorldHandler)

	r.GET("/health", s.healthHandler)

	authRoutes := r.Group("/auth")
	authRoutes.POST("/login", s.authHandler.Login)

	adminRoutes := r.Group("/admin", s.authMiddleware())
	adminRoutes.GET("/me", s.adminHandler.Me)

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
	return auth.Middleware(s.jwtManager)
}
