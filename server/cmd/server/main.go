package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/cinetrack/backend/internal/config"
	"github.com/cinetrack/backend/internal/database"
	"github.com/cinetrack/backend/internal/handler"
	"github.com/cinetrack/backend/internal/repository"
	"github.com/cinetrack/backend/internal/router"
	"github.com/cinetrack/backend/internal/service"
)

func main() {
	cfg := config.LoadConfig()

	mongoConn, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("failed to connect to MongoDB: %v", err)
	}

	defer func() {
		if err := mongoConn.Close(context.Background()); err != nil {
			log.Printf("error closing Mongo connection: %v", err)
		}
	}()

	userRepo := repository.NewUserRepository(mongoConn.Database)
	commentRepo := repository.NewCommentRepository(mongoConn.Database)
	messageRepo := repository.NewMessageRepository(mongoConn.Database)

	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	userService := service.NewUserService(userRepo, commentRepo)
	movieService := service.NewMovieService(commentRepo, cfg.TmdbAPIKey)
	messageService := service.NewMessageService(messageRepo, userRepo)

	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	movieHandler := handler.NewMovieHandler(movieService, userService)
	messageHandler := handler.NewMessageHandler(messageService, userService)

	app := router.Register(cfg, authHandler, userHandler, movieHandler, messageHandler)

	go func() {
		if err := app.Run(":" + cfg.ServerPort); err != nil {
			log.Fatalf("server exited: %v", err)
		}
	}()

	log.Printf("server running on port %s", cfg.ServerPort)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("shutting down server")
}
