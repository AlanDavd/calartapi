package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/alandavd/calart/calartapi/internal/adapters/db"
	"github.com/alandavd/calart/calartapi/internal/application"
	"github.com/alandavd/calart/calartapi/internal/ports"
	"github.com/alandavd/calart/calartapi/pkg/config"

	handlers "github.com/alandavd/calart/calartapi/internal/adapters/http"
)

func main() {
	log.Println("Starting server")

	log.Println("Loading configuration")
	config := config.LoadConfigFlags()

	log.Println("Loading database")
	conn, err := db.NewPostgresDB(context.Background(), config)
	if err != nil {
		log.Fatalf("could not connect to database: %s\n", err)
	}

	log.Println("Loading repositories")
	dogRepo, err := db.NewDogRepository(conn)
	if err != nil {
		log.Fatalf("could not load dog repo: %s\n", err)
	}
	reportRepo, err := db.NewReportRepository(conn)
	if err != nil {
		log.Fatalf("could not load report repo: %s\n", err)
	}
	userRepo, err := db.NewUserRepository(conn)
	if err != nil {
		log.Fatalf("could not load user repo: %s\n", err)
	}

	log.Println("Loading services")
	emailNotifier := application.NewEmailNotifier(nil) // TODO: Provide AlertRepository's Email implementation
	_ = emailNotifier
	dummyNotifier := application.NewDummyNotifier() // TODO: Provide dummy implementation
	_ = dummyNotifier

	broker := handlers.NewSSEBroker()
	inAppNotifier := application.NewInAppNotifier(reportRepo, broker)

	multiNotifier := application.NewMultiChannelNotifier(config.Env(), []ports.AlertNotifier{
		inAppNotifier,
	})
	reportService := application.NewReportService(reportRepo, dogRepo, userRepo, multiNotifier)

	log.Println("Loading handlers")
	imageService := application.NewImageService(config)
	dogHandler := handlers.NewDogHandler(dogRepo, imageService)
	userHandler := handlers.NewUserHandler(userRepo)
	reportHandler := handlers.NewReportHandler(reportService, reportRepo)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(gin.Logger())
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://127.0.0.1:3000", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	router.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "Welcome Gin Server")
	})
	router.GET("/images/:filename", func(c *gin.Context) {
		filename := c.Param("filename")
		err := imageService.ServeImage(c.Writer, c.Request, filename)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "image not found"})
			return
		}
	})

	dogHandler.RegisterRoutes(router)
	userHandler.RegisterRoutes(router)
	reportHandler.RegisterRoutes(router)
	router.GET("/alerts/stream/:id", broker.SSEAlertsHandler)

	server := &http.Server{
		Addr:              config.ServerAddress(),
		Handler:           router,
		ReadTimeout:       30 * time.Second,
		ReadHeaderTimeout: 30 * time.Second,
		WriteTimeout:      30 * time.Second,
	}

	// Initializing the server in a goroutine so that it won't block the graceful
	// shutdown handling below.
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server listening failed: %s\n", err)
		}
	}()

	// Create context that listens for the interrupt signal from the OS.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Listen for the interrupt signal.
	<-ctx.Done()

	// Restore default behavior on the interrupt signal and notify user of shutdown.
	stop()
	log.Println("shutting down gracefully, press Ctrl+C again to force")

	// The context is used to inform the server it has 5 seconds to finish the request it
	// is currently handling.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown: ", err)
	}

	log.Println("Server exiting")
}
