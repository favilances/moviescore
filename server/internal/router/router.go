package router

import (
	"net/http"
	"time"

	"github.com/cinetrack/backend/internal/config"
	"github.com/cinetrack/backend/internal/handler"
	"github.com/cinetrack/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

// Register configures the gin router and routes.
func Register(cfg config.Config, authHandler *handler.AuthHandler, userHandler *handler.UserHandler, movieHandler *handler.MovieHandler, messageHandler *handler.MessageHandler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(corsMiddleware(cfg))

	api := r.Group("/api")
	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "timestamp": time.Now()})
	})

	auth := api.Group("/auth")
	auth.POST("/register", authHandler.Register)
	auth.POST("/login", authHandler.Login)

	api.GET("/users/search", userHandler.Search)
	api.GET("/users/:id", userHandler.Show)

	movies := api.Group("/movies")
	movies.GET("/discover", movieHandler.Discover)
	movies.GET("/search", movieHandler.Search)
	movies.GET("/:imdbId", movieHandler.Metadata)
	movies.GET("/:imdbId/comments", movieHandler.Comments)

	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(cfg))

	protected.GET("/users/me", userHandler.Me)
	protected.PUT("/users/me", userHandler.Update)
	protected.POST("/users/me/watchlist", userHandler.UpsertWatch)
	protected.DELETE("/users/me/watchlist/:imdbId", userHandler.RemoveWatch)
	protected.POST("/users/me/pinned", userHandler.AddPinned)
	protected.DELETE("/users/me/pinned/:imdbId", userHandler.RemovePinned)

	protected.POST("/movies/:imdbId/comments", movieHandler.AddComment)

	protected.GET("/messages/contacts", messageHandler.Contacts)
	protected.GET("/messages/:userId", messageHandler.Conversation)
	protected.POST("/messages", messageHandler.Send)

	return r
}

func corsMiddleware(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		} else {
			c.Writer.Header().Set("Access-Control-Allow-Origin", cfg.ClientOrigin)
		}
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
