package main

import (
	"flag"
	"log"
	"net/http"

	"jet/internals/config"
	"jet/internals/handlers"
	"jet/internals/middleware"
	"jet/internals/repositories"
	"jet/internals/services"
	"jet/pkg/database"

	"github.com/gin-gonic/gin"
)

func main() {
	migrateOnly := flag.Bool("migrate-only", false, "Run database migrations and exit")
	flag.Parse()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	db, err := database.NewDatabase(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("Checking & executing database migrations...")
	if err := database.RunMigrations(db, cfg.MigrationsDir); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	if *migrateOnly {
		log.Println("Migrations executed successfully. Exiting.")
		return
	}

	// Repositories
	userRepo := repositories.NewUserRepository(db)
	profileRepo := repositories.NewProfileRepository(db)

	// Services
	authService := services.NewAuthService(userRepo, profileRepo, cfg)
	profileService := services.NewProfileService(profileRepo)
	userService := services.NewUserService(userRepo, profileRepo)

	// Handlers
	healthHandler := handlers.NewHealthHandler()
	authHandler := handlers.NewAuthHandler(authService)
	profileHandler := handlers.NewProfileHandler(profileService)
	userHandler := handlers.NewUserHandler(userService)

	// Router setup
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.LoggingMiddleware())
	router.Use(middleware.CORSMiddleware(cfg.CORSOrigin))

	// Health check
	router.GET("/health", healthHandler.Health)

	// API v1
	v1 := router.Group("/api/v1")
	{
		// Public Auth
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
		}

		// Public Profiles & Users
		v1.GET("/profiles/:username", profileHandler.GetProfile)
		v1.GET("/users/search", userHandler.Search)
		v1.GET("/users/:id", userHandler.GetByID)

		// Protected endpoints
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
		{
			protected.GET("/auth/me", authHandler.GetMe)
			protected.GET("/profiles/me", profileHandler.GetMyProfile)
			protected.PUT("/profiles/me", profileHandler.UpdateProfile)
			protected.PUT("/profiles/me/socials", profileHandler.UpdateSocialLinks)
		}
	}

	log.Printf("HelloDev Backend API starting on port %s...", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		log.Fatalf("Server terminated: %v", err)
	}
}
