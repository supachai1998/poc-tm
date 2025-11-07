package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/supachai1998/poc-tm/internal/api/handlers"
	"github.com/supachai1998/poc-tm/internal/api/middleware"
	"github.com/supachai1998/poc-tm/internal/repository/postgres"
	"github.com/supachai1998/poc-tm/internal/service"
	"github.com/supachai1998/poc-tm/internal/statemachine"
	"github.com/supachai1998/poc-tm/pkg/database"
)

func main() {
	// Initialize context
	ctx := context.Background()

	// Setup database connection
	dbConfig := database.DefaultConfig()
	// Override with environment variables if present
	if dbHost := os.Getenv("DB_HOST"); dbHost != "" {
		dbConfig.Host = dbHost
	}
	if dbUser := os.Getenv("DB_USER"); dbUser != "" {
		dbConfig.User = dbUser
	}
	if dbPass := os.Getenv("DB_PASSWORD"); dbPass != "" {
		dbConfig.Password = dbPass
	}
	if dbName := os.Getenv("DB_NAME"); dbName != "" {
		dbConfig.Database = dbName
	}

	pool, err := database.NewPool(ctx, dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Initialize repositories
	activityRepo := postgres.NewActivityRepository(pool)
	eventRepo := postgres.NewEventRepository(pool)
	mappingRepo := postgres.NewMappingRepository(pool)

	// Initialize state machine
	stateMachine := statemachine.NewEventStateMachine(
		pool,
		eventRepo,
		activityRepo,
		mappingRepo,
	)

	// Initialize services
	activityService := service.NewActivityService(pool, activityRepo, mappingRepo)
	eventService := service.NewEventService(pool, eventRepo, stateMachine)
	progressCalculator := service.NewProgressCalculator(pool, eventRepo, mappingRepo)

	// Initialize handlers
	activityHandler := handlers.NewActivityHandler(activityService, progressCalculator)
	eventHandler := handlers.NewEventHandler(eventService)

	// Setup Gin router
	router := setupRouter(activityHandler, eventHandler)

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Start server
	log.Printf("Starting server on port %s...", port)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := router.Run(":" + port); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down server...")

	// Allow time for cleanup
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	log.Println("Server stopped")
}

// setupRouter configures the Gin router with routes and middleware
func setupRouter(
	activityHandler *handlers.ActivityHandler,
	eventHandler *handlers.EventHandler,
) *gin.Engine {
	router := gin.New()

	// Global middleware
	router.Use(gin.Recovery())
	router.Use(middleware.ErrorHandler())
	router.Use(middleware.RequestLogger())
	router.Use(middleware.CORS())

	// Health check endpoint (no auth required)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "healthy",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	v1.Use(middleware.APIKeyAuth()) // Apply auth to all v1 routes
	{
		// Activity routes
		activities := v1.Group("/activities")
		{
			activities.GET("", activityHandler.ListActivities)
			activities.GET("/:id", activityHandler.GetActivity)
			activities.GET("/:id/progress", activityHandler.GetActivityProgress)
			activities.POST("/:id/events", activityHandler.MapEventsToActivity)
			activities.DELETE("/:activityId/events/:eventId", activityHandler.UnmapEventFromActivity)
		}

		// Event routes
		events := v1.Group("/events")
		{
			events.GET("/:id", eventHandler.GetEvent)
			events.POST("/:id/start", eventHandler.StartEvent)
			events.POST("/:id/complete", eventHandler.CompleteEvent)
			events.POST("/batch", eventHandler.BatchCreateEvents)
		}
	}

	return router
}
