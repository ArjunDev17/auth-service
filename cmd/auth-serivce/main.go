package main

import (
	"fmt"

	"github.com/arjunsingh/auth-service/internal/handler"
	"github.com/arjunsingh/auth-service/internal/middleware"
	"github.com/arjunsingh/auth-service/internal/repository"
	"github.com/arjunsingh/auth-service/internal/service"
	"github.com/arjunsingh/auth-service/pkg/config"
	"github.com/arjunsingh/auth-service/pkg/logger"
	"github.com/gin-gonic/gin"
)

// main function: initialize components and start the Gin server.
func main() {
	// load configuration
	cfg := config.LoadConfig()

	// init redis repository
	redisRepo := repository.NewRedisRepository(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)

	// init auth service
	authSvc := service.NewAuthService(redisRepo, cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)

	// initialize handler
	authHandler := handler.NewAuthHandler(authSvc)

	// create gin engine
	router := gin.Default()

	// bind routes
	v1 := router.Group("/api/v1")
	{
		// public
		v1.POST("/login", authHandler.Login)
		v1.POST("/refresh", authHandler.Refresh)
		v1.POST("/logout", authHandler.Logout)

		// protected group using middleware
		protected := v1.Group("/protected")
		// inject redis blacklist checker into middleware
		protected.Use(middleware.JWTMiddleware(cfg.JWTSecret, func(token string) (bool, error) {
			// check redis blacklist
			return redisRepo.IsAccessTokenBlacklisted(token)
		}))
		{
			protected.GET("/hello", authHandler.Protected)
		}
	}

	// start server
	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	logger.Info("starting auth service on " + addr)
	_ = router.Run(addr)
}
