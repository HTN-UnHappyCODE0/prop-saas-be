package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/config"
	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/db"
	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/handler"
	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/middleware"
	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/service"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	// 1. Setup structured logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	slog.Info("Starting Prop SaaS Backend Foundation...")

	// 2. Load Configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		slog.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	// 3. Connect to Database Pool
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel() // để giải phóng tài nguyên của context, defer

	// Tự động kiểm tra và chạy SQL Migrations
	if err := db.RunMigrations(cfg.DatabaseURL, "migrations"); err != nil {
		slog.Warn("Could not run auto migrations (DB might not be ready or migrations already applied)", "error", err)
	}

	pool, err := db.NewPool(ctx, cfg)
	if err != nil {
		slog.Error("Failed to initialize database pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// 4. Initialize Services & Handlers
	authService := service.NewAuthService(pool, cfg)
	authHandler := handler.NewAuthHandler(authService)

	buildingService := service.NewBuildingService(pool)
	buildingHandler := handler.NewBuildingHandler(buildingService)

	roomService := service.NewRoomService(pool)
	roomHandler := handler.NewRoomHandler(roomService)

	contractService := service.NewContractService(pool)
	contractHandler := handler.NewContractHandler(contractService)

	meterReadingService := service.NewMeterReadingService(pool)
	meterReadingHandler := handler.NewMeterReadingHandler(meterReadingService)

	invoiceService := service.NewInvoiceService(pool, cfg)
	invoiceHandler := handler.NewInvoiceHandler(invoiceService)

	webhookService := service.NewWebhookService(pool, cfg)
	webhookHandler := handler.NewWebhookHandler(webhookService)

	// 5. Initialize Chi Router
	r := chi.NewRouter()

	// Global Middlewares
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(chiMiddleware.Timeout(60 * time.Second))

	// CORS Middleware (Cho phép Frontend kết nối từ mọi Origin trong môi trường Dev)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "X-Request-ID", "X-Webhook-Secret"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // 5 minutes
	}))

	// Health Check Route (Public)
	r.Get("/api/v1/health", handler.HealthCheckHandler)

	// Public Auth Routes
	r.Post("/api/v1/auth/register", authHandler.Register)
	r.Post("/api/v1/auth/login", authHandler.Login)
	r.Post("/api/v1/auth/refresh", authHandler.RefreshToken)

	// Public Webhook Routes (Cổng thanh toán SePay / PayOS / Casso gọi vào)
	r.Post("/api/v1/webhooks/payment", webhookHandler.PaymentWebhook)

	// Protected V1 API Group (Yêu cầu JWT Token)
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(cfg.JWTSecret))

		// Auth profile
		r.Get("/api/v1/auth/me", authHandler.Me)

		// Buildings APIs
		r.Post("/api/v1/buildings", buildingHandler.Create)
		r.Get("/api/v1/buildings", buildingHandler.List)
		r.Get("/api/v1/buildings/{id}", buildingHandler.GetByID)
		r.Put("/api/v1/buildings/{id}", buildingHandler.Update)
		r.Delete("/api/v1/buildings/{id}", buildingHandler.Delete)

		// Rooms APIs
		r.Post("/api/v1/rooms", roomHandler.Create)
		r.Get("/api/v1/rooms", roomHandler.List)
		r.Get("/api/v1/rooms/{id}", roomHandler.GetByID)
		r.Put("/api/v1/rooms/{id}", roomHandler.Update)
		r.Patch("/api/v1/rooms/{id}/status", roomHandler.UpdateStatus)
		r.Delete("/api/v1/rooms/{id}", roomHandler.Delete)

		// Contracts APIs
		r.Post("/api/v1/contracts", contractHandler.Create)
		r.Get("/api/v1/contracts", contractHandler.List)
		r.Get("/api/v1/contracts/{id}", contractHandler.GetByID)
		r.Put("/api/v1/contracts/{id}", contractHandler.Update)
		r.Post("/api/v1/contracts/{id}/terminate", contractHandler.Terminate)
		r.Delete("/api/v1/contracts/{id}", contractHandler.Delete)

		// Meter Readings APIs
		r.Post("/api/v1/meter-readings", meterReadingHandler.Create)
		r.Get("/api/v1/meter-readings", meterReadingHandler.List)
		r.Get("/api/v1/meter-readings/latest", meterReadingHandler.Latest)
		r.Get("/api/v1/meter-readings/{id}", meterReadingHandler.GetByID)
		r.Delete("/api/v1/meter-readings/{id}", meterReadingHandler.Delete)

		// Invoices APIs
		r.Post("/api/v1/invoices/generate", invoiceHandler.Generate)
		r.Get("/api/v1/invoices", invoiceHandler.List)
		r.Get("/api/v1/invoices/{id}", invoiceHandler.GetByID)
		r.Get("/api/v1/invoices/{id}/qr", invoiceHandler.GetQR)
		r.Patch("/api/v1/invoices/{id}/payment-status", invoiceHandler.UpdatePaymentStatus)
		r.Delete("/api/v1/invoices/{id}", invoiceHandler.Delete)
	})

	// 5. Start HTTP Server with Graceful Shutdown
	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.ServerPort),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info(fmt.Sprintf("Server listening on port %s", cfg.ServerPort), "environment", cfg.Environment)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server listener failed", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Shutting down server gracefully...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
	} else {
		slog.Info("Server stopped cleanly")
	}
}
