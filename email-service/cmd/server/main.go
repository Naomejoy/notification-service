// package main

// import (
// 	"context"
// 	"fmt"
// 	"log"
// 	"net/http"
// 	"os"
// 	"os/signal"
// 	"syscall"
// 	"time"

// 	"email-service/internal/config"
// 	"email-service/internal/database"
// 	"email-service/internal/handlers"
// 	"email-service/internal/kafka"
// 	"email-service/internal/models"
// 	"email-service/internal/repository"
// 	"email-service/internal/service"
// 	"email-service/internal/smtp"
// 	seeder "email-service/internal/utils"
// 	workers "email-service/internal/worker"

// 	routes "email-service/api"

// 	_ "email-service/docs"

// 	"github.com/gin-gonic/gin"
// 	"github.com/joho/godotenv"
// 	swaggerFiles "github.com/swaggo/files"
// 	ginSwagger "github.com/swaggo/gin-swagger"
// )

// // @title Email Notification Service API
// // @version 1.0
// // @description Production-grade Email Notification Service for sending transactional emails
// // @contact.name API Support
// // @contact.email support@example.com
// // @license.name MIT
// // @host localhost:8083
// // @BasePath /
// // @schemes http https
// func main() {
// 	// ==================== 1. Load environment variables ====================
// 	_ = godotenv.Load() // optional .env

// 	// LoadConfig() populates config.AppConfig global variable
// 	config.LoadConfig()
// 	cfg := config.AppConfig
// 	log.Printf("✅ Configuration loaded: Env=%s, Server Port=%s", cfg.Server.Env, cfg.Server.Port)
// 	// ==================== 2. Connect to database ====================
// 	db, err := database.ConnectDatabase(cfg.Database)
// 	if err != nil {
// 		log.Fatalf("Database connection failed: %v", err)
// 	}
// 	log.Println("Connected to PostgreSQL")
// 	if err := seeder.SeedTemplates(db, "internal/templates"); err != nil {
// 		log.Fatalf("Template seeding failed: %v", err)
// 	}
// 	log.Println(" Templates seeded")

// 	// ==================== repositories ====================
// 	emailRepo := repository.NewEmailRepository(db)
// 	templateRepo := repository.NewTemplateRepository(db)
// 	log.Println(" Repositories created")

// 	// ==================== services ====================
// 	emailService := service.NewEmailService(emailRepo)
// 	templateService := service.NewTemplateService(templateRepo)
// 	templateRenderer := service.NewTemplateRendererService(templateService)
// 	log.Println(" Services created")

// 	smtpService := smtp.NewSMTPService(cfg.SMTP)
// 	log.Println(" SMTP service created")

// 	// ==================== 6. Create Kafka producer ====================
// 	kafkaProducer, err := kafka.NewProducer(cfg.Kafka)
// 	if err != nil {
// 		log.Fatalf("Kafka producer creation failed: %v", err)
// 	}
// 	defer kafkaProducer.Close()
// 	log.Println(" Kafka producer created")

// 	// ==================== job queue ====================
// 	jobQueue := make(chan *models.Email, 1000) // buffered channel for email jobs

// 	// ==================== 8. Create Kafka consumer ====================
// 	kafkaConsumer, err := kafka.NewConsumer(cfg.Kafka, jobQueue, 1)
// 	if err != nil {
// 		log.Fatalf(" Kafka consumer creation failed: %v", err)
// 	}
// 	defer kafkaConsumer.Stop()

// 	if err := kafkaConsumer.Start(); err != nil {
// 		log.Fatalf("Kafka consumer start failed: %v", err)
// 	}
// 	log.Println(" Kafka consumer started")

// 	// ==================== Start worker pool ====================
// 	workerPool := workers.NewWorkerPool(cfg.Kafka.WorkerCount, jobQueue, emailService, smtpService)
// 	workerPool.Start()
// 	log.Printf("Worker pool started with %d workers", cfg.Kafka.WorkerCount)

// 	// ==================== configure Gin ====================
// 	if cfg.Server.Env == "production" {
// 		gin.SetMode(gin.ReleaseMode)
// 	}
// 	router := gin.Default()
// 	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
// 	emailHandler := handlers.NewEmailHandler(emailService, templateService, templateRenderer, kafkaProducer)
// 	templateHandler := handlers.NewTemplateHandler(templateService, templateRenderer)
// 	routes.RegisterRoutes(router, emailHandler, templateHandler)

// 	// ==================== 14. Create HTTP server ====================
// 	server := &http.Server{
// 		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
// 		Handler:      router,
// 		ReadTimeout:  time.Duration(cfg.Server.Timeout) * time.Second,
// 		WriteTimeout: time.Duration(cfg.Server.Timeout) * time.Second,
// 		IdleTimeout:  30 * time.Second,
// 	}

// 	// ==================== 15. Start server in background ====================
// 	go func() {
// 		log.Printf(" Server starting on http://localhost%s", server.Addr)
// 		log.Printf(" Swagger: http://localhost%s/swagger/index.html", server.Addr)
// 		log.Printf(" Health check: http://localhost%s/health", server.Addr)
// 		log.Printf(" Send email: POST http://localhost%s/api/v1/emails", server.Addr)

// 		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
// 			log.Fatalf(" Server error: %v", err)
// 		}
// 	}()

// 	// ==================== Wait for shutdown signal ====================
// 	sigChan := make(chan os.Signal, 1)
// 	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
// 	sig := <-sigChan
// 	log.Printf("Received shutdown signal: %v", sig)

// 	// ==================== 17. Graceful shutdown ====================
// 	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
// 	defer cancel()

// 	log.Println("Initiating graceful shutdown...")

// 	// Stop HTTP server
// 	if err := server.Shutdown(ctx); err != nil {
// 		log.Printf("Server shutdown error: %v", err)
// 	}

// 	// Stop worker pool
// 	workerPool.Stop()
// 	log.Println("✅ Worker pool stopped")

// 	// Stop Kafka consumer
// 	kafkaConsumer.Stop()
// 	log.Println("✅ Kafka consumer stopped")

// 	// Close database connection
// 	sqlDB, err := db.DB()
// 	if err == nil {
// 		sqlDB.Close()
// 		log.Println(" Database connection closed")
// 	}

//		log.Println(" Shutdown complete")
//	}
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"email-service/internal/config"
	"email-service/internal/database"
	"email-service/internal/handlers"
	"email-service/internal/kafka"
	"email-service/internal/repository"
	"email-service/internal/service"
	"email-service/internal/smtp"
	"email-service/internal/utils"
	workers "email-service/internal/worker"

	routes "email-service/api"

	_ "email-service/docs"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Email Notification Service API
// @version 1.0
// @description Production-grade Email Notification Service for sending transactional emails
// @contact.name API Support
// @contact.email support@example.com
// @license.name MIT
// @host localhost:8083
// @BasePath /
// @schemes http https
func main() {
	// ==================== Load environment ====================
	_ = godotenv.Load()
	config.LoadConfig()
	cfg := config.AppConfig
	log.Printf("✅ Configuration loaded: Env=%s, Port=%s", cfg.Server.Env, cfg.Server.Port)

	// ==================== Connect to database ====================
	db, err := database.ConnectDatabase(cfg.Database)
	if err != nil {
		log.Fatalf("❌ Database connection failed: %v", err)
	}
	log.Println("✅ Connected to PostgreSQL")

	if err := utils.SeedTemplates(db, "internal/templates"); err != nil {
		log.Fatalf("❌ Template seeding failed: %v", err)
	}
	log.Println("✅ Templates seeded")

	// ==================== Create repositories ====================
	emailRepo := repository.NewEmailRepository(db)
	templateRepo := repository.NewTemplateRepository(db)
	log.Println("✅ Repositories created")

	// ==================== Create services ====================
	emailService := service.NewEmailService(emailRepo)
	templateService := service.NewTemplateService(templateRepo)
	templateRenderer := service.NewTemplateRendererService(templateService)
	smtpService := smtp.NewSMTPService(cfg.SMTP)
	log.Println("✅ Services created")

	// ==================== Create Kafka producer ====================
	kafkaProducer, err := kafka.NewProducer(cfg.Kafka)
	if err != nil {
		log.Fatalf("❌ Kafka producer creation failed: %v", err)
	}
	defer kafkaProducer.Close()
	log.Println("✅ Kafka producer created")

	// ==================== Create Priority Worker Pool ====================
	workerConfig := workers.WorkerPoolConfig{
		UrgentWorkers: 5,
		HighWorkers:   3,
		NormalWorkers: 2,
		LowWorkers:    1,
		QueueSize:     100,
	}
	workerPool := workers.NewPriorityWorkerPool(emailService, smtpService, workerConfig)
	workerPool.Start()
	defer workerPool.Stop()
	log.Printf("✅ Priority worker pool started: %d urgent, %d high, %d normal, %d low workers",
		workerConfig.UrgentWorkers, workerConfig.HighWorkers, workerConfig.NormalWorkers, workerConfig.LowWorkers)

	// ==================== Create Kafka consumer ====================
	kafkaConsumer, err := kafka.NewConsumer(cfg.Kafka, workerPool)
	if err != nil {
		log.Fatalf("❌ Kafka consumer creation failed: %v", err)
	}
	defer kafkaConsumer.Stop()

	if err := kafkaConsumer.Start(); err != nil {
		log.Fatalf("Kafka consumer start failed: %v", err)
	}
	log.Println("✅ Kafka consumer started")

	// ==================== Configure Gin ====================
	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.Default()
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// ==================== Create handlers ====================
	emailHandler := handlers.NewEmailHandler(emailService, templateService, templateRenderer, kafkaProducer)
	templateHandler := handlers.NewTemplateHandler(templateService, templateRenderer)
	routes.RegisterRoutes(router, emailHandler, templateHandler)

	// ==================== Create HTTP server ====================
	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.Timeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.Timeout) * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	// ==================== Start server ====================
	go func() {
		log.Printf(" Server starting on http://localhost%s", server.Addr)
		log.Printf(" Swagger: http://localhost%s/swagger/index.html", server.Addr)
		log.Printf(" Health: http://localhost%s/health", server.Addr)
		log.Printf(" Emails: POST http://localhost%s/api/v1/emails", server.Addr)
		log.Printf("Worker Stats: GET http://localhost%s/api/v1/admin/worker-stats", server.Addr)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf(" Server error: %v", err)
		}
	}()

	// ==================== Wait for shutdown signal ====================
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	sig := <-sigChan
	log.Printf(" Received shutdown signal: %v", sig)

	// ==================== Graceful shutdown ====================
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	log.Println(" Initiating graceful shutdown...")

	if err := server.Shutdown(ctx); err != nil {
		log.Printf(" Server shutdown error: %v", err)
	}
	log.Println("✅ HTTP server stopped")

	// workerPool.Stop() and kafkaConsumer.Stop() called via defer

	sqlDB, err := db.DB()
	if err == nil {
		sqlDB.Close()
		log.Println("Database connection closed")
	}

	log.Println("Shutdown complete")
}
