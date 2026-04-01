package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/supportr-ai/bland-integration-go/config"
	_ "github.com/supportr-ai/bland-integration-go/docs"
	"github.com/supportr-ai/bland-integration-go/internal/bland"
	"github.com/supportr-ai/bland-integration-go/internal/handler"
	"github.com/supportr-ai/bland-integration-go/internal/twilio"
)

// @title Bland AI Integration API
// @version 1.0
// @description API for purchasing and managing phone numbers with Bland AI integration
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	twilioClient := twilio.NewClient(cfg.Twilio.AccountSID, cfg.Twilio.AuthToken, cfg.Twilio.AddressSID, cfg.Twilio.BundleSID)
	blandClient := bland.NewClient(cfg.Bland.APIKey, cfg.Bland.EncryptedKey, cfg.Bland.APIURL, cfg.Bland.Timeout)

	h := handler.NewHandler(twilioClient, blandClient)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/numbers/purchase", h.PurchaseNumber)
	mux.HandleFunc("POST /api/v1/numbers/{phone_number}/integrate", h.IntegrateNumber)
	mux.HandleFunc("GET /api/v1/numbers/{phone_number}", h.GetNumberConfig)
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("GET /swagger/", httpSwagger.WrapHandler)

	server := &http.Server{
		Addr:    cfg.Server.Address,
		Handler: mux,
	}

	go func() {
		logger.Info("server starting", "address", cfg.Server.Address)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server")
	if err := server.Shutdown(context.Background()); err != nil {
		logger.Error("server shutdown error", "error", err)
	}
}
