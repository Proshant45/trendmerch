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

	"github.com/getsentry/sentry-go"
	sentryslog "github.com/getsentry/sentry-go/slog"

	"trendmerch-api/internal/admin"
	"trendmerch-api/internal/auth"
	"trendmerch-api/internal/catalog"
	"trendmerch-api/internal/config"
	"trendmerch-api/internal/courier"
	"trendmerch-api/internal/customer"
	"trendmerch-api/internal/database"
	"trendmerch-api/internal/documents"
	"trendmerch-api/internal/drops"
	"trendmerch-api/internal/notices"
	"trendmerch-api/internal/orders"
	"trendmerch-api/internal/reviews"
	"trendmerch-api/internal/server"
	"trendmerch-api/internal/storage"
)

func gracefulShutdown(apiServer *http.Server, done chan bool) {
	// Create context that listens for the interrupt signal from the OS.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Listen for the interrupt signal.
	<-ctx.Done()

	slog.Info("shutting down gracefully, press Ctrl+C again to force")
	stop() // Allow Ctrl+C to force shutdown

	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := apiServer.Shutdown(ctx); err != nil {
		slog.Error("server forced to shutdown", "error", err)
	}

	slog.Info("server exiting")

	// Notify the main goroutine that the shutdown is complete
	done <- true
}

func main() {
	jsonHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	slog.SetDefault(slog.New(jsonHandler))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}

	if err := sentry.Init(sentry.ClientOptions{
		Dsn:              cfg.Sentry.DSN,
		Environment:      cfg.Sentry.Environment,
		Release:          cfg.Sentry.Release,
		EnableTracing:    cfg.Sentry.EnableTracing,
		TracesSampleRate: cfg.Sentry.TracesSampleRate,
		DisableLogs:      !cfg.Sentry.EnableLogs,
		DisableMetrics:   !cfg.Sentry.EnableMetrics,
	}); err != nil {
		slog.Error("initialize sentry", "error", err)
		os.Exit(1)
	}
	defer sentry.Flush(2 * time.Second)
	if cfg.Sentry.EnableLogs && cfg.Sentry.DSN != "" {
		slog.SetDefault(newSentryLogger(jsonHandler, context.Background()))
	}
	if cfg.Sentry.DSN == "" {
		slog.Info("sentry error reporting disabled; SENTRY_DSN is not configured")
	} else {
		slog.Info("sentry observability configured",
			"error_monitoring", true,
			"logs", cfg.Sentry.EnableLogs,
			"metrics", cfg.Sentry.EnableMetrics,
			"tracing", cfg.Sentry.EnableTracing,
			"traces_sample_rate", cfg.Sentry.TracesSampleRate,
		)
	}

	db, err := database.New(cfg.Database)
	if err != nil {
		slog.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	jwtManager, err := auth.NewJWTManager(cfg.Auth.JWTSecret, cfg.Auth.JWTTTL)
	if err != nil {
		slog.Error("configure jwt", "error", err)
		os.Exit(1)
	}

	adminRepo := admin.NewRepository(db.DB())
	adminSvc := admin.NewService(adminRepo)
	adminHandler := admin.NewHandler(adminSvc)

	authUsers := admin.NewAuthUserStore(adminRepo)
	// Customer module
	customerRepo := customer.NewRepository(db.DB())
	otpSender := customer.NewConsoleSender()
	emailSender := customer.NewSMTPSender(customer.SMTPConfig{Host: cfg.Email.Host, Port: cfg.Email.Port, Username: cfg.Email.Username, Password: cfg.Email.Password, FromAddress: cfg.Email.FromAddress, FromName: cfg.Email.FromName, TLSMode: cfg.Email.TLSMode, Timeout: cfg.Email.Timeout})
	customerSvc := customer.NewService(customerRepo, otpSender, jwtManager, customer.WithEmailAuth(emailSender, cfg.Email.OTPPepper), customer.WithPhoneOTPEnabled(cfg.SMSOTPEnabled))
	customerHandler := customer.NewHandler(customerSvc)
	authSvc := auth.NewService(authUsers, jwtManager, customerRepo)
	authHandler := auth.NewHandler(authSvc)

	var imageSigner catalog.ImageUploadSigner
	if cfg.Storage.Configured() {
		imageSigner, err = storage.NewR2ImageSigner(context.Background(), cfg.Storage)
		if err != nil {
			slog.Error("configure r2 image signer", "error", err)
			os.Exit(1)
		}
	} else {
		slog.Warn("r2 image storage is not configured; product image upload-url endpoint will be unavailable")
	}

	catalogRepo := catalog.NewRepository(db.DB())
	catalogSvc := catalog.NewServiceWithDependencies(catalogRepo, imageSigner, drops.NewCatalogCommitmentReader(db.DB()))
	catalogHandler := catalog.NewHandler(catalogSvc)

	// Drops module
	productReader := drops.NewCatalogProductReader(catalogRepo)
	dropsRepo := drops.NewRepository(db.DB())
	dropsSvc := drops.NewService(dropsRepo, productReader)
	dropsHandler := drops.NewHandler(dropsSvc)
	dropsLifecycle := drops.NewLifecycleService(dropsRepo, productReader, drops.NewLifecycleStore(db.DB()))
	dropsHandler.SetLifecycleService(dropsLifecycle)
	productionSvc := drops.NewProductionService(db.DB())
	dropsHandler.SetProductionService(productionSvc)
	stopDropWorker := drops.StartWindowWorker(drops.NewDueWindowReader(db.DB()), dropsLifecycle, time.Minute)
	defer stopDropWorker()
	stopProductionWorker := drops.StartProductionWorker(productionSvc, time.Minute)
	defer stopProductionWorker()
	noticeService := notices.NewService(notices.NewRepository(db.DB()), notices.ConsoleAdapter{}, notices.ConsoleAdapter{})
	stopNoticeWorker := notices.StartWorker(noticeService, time.Minute)
	defer stopNoticeWorker()

	// Orders module
	ordersCatalogReader := orders.NewCatalogProductReader(catalogRepo)
	ordersDropReader := orders.NewDropCampaignReader(dropsRepo)
	ordersCustomerReader := orders.NewCustomerReader(customerSvc)
	ordersRepo := orders.NewRepository(db.DB())
	ordersSvc := orders.NewService(ordersRepo, ordersCatalogReader, ordersDropReader, ordersCustomerReader, orders.NewPostgresTransactionRunner(db.DB()))
	ordersHandler := orders.NewCompleteReadyStockHandler(ordersSvc, orders.NewReadyStockLifecycle(db.DB()), orders.NewReadyStockFinancial(db.DB()), orders.NewReadyStockReturns(db.DB()))
	ordersHandler.SetGuestOrderTokens(jwtManager)
	ordersHandler.SetReadyStockCheckout(orders.NewReadyStockCheckout(db.DB(), ordersCatalogReader, ordersCustomerReader))
	ordersHandler.SetReadyStockPaymentAttempts(orders.NewReadyStockPaymentAttemptsWithDropReader(db.DB(), ordersDropReader))
	ordersHandler.SetCouponAdminService(orders.NewCouponAdminService(db.DB()))
	documentsHandler := documents.NewHandler(documents.NewService(db.DB()))
	tokenStore, err := courier.NewSQLTokenStore(db.DB(), cfg.Pathao.TokenEncryptionKey)
	if err != nil {
		slog.Error("configure courier token encryption", "error", err)
		os.Exit(1)
	}
	pathaoAdapter := courier.NewPathaoAdapter(cfg.Pathao, nil, tokenStore)
	weightSnapshots := orders.NewShippingWeightSnapshotRepairer(orders.NewShippingWeightSnapshotRepository(db.DB()))
	courierHandler := courier.NewHandler(courier.NewService(db.DB(), pathaoAdapter, cfg.Pathao.Enabled, cfg.Pathao.DefaultStoreID, weightSnapshots), cfg.Pathao.WebhookSecret, cfg.Pathao.WebhookIntegrationHeader)
	stopExpiryWorker := orders.StartReadyStockExpiryWorker(db.DB(), 24*time.Hour, 15*time.Minute)
	defer stopExpiryWorker()

	// Reviews module
	reviewsVerifier := reviews.NewDbOrderVerifier(db.DB())
	reviewsProfileReader := reviews.NewCustomerServiceProfileReader(customerSvc)
	reviewsRepo := reviews.NewRepository(db.DB())
	reviewsSvc := reviews.NewService(reviewsRepo, reviewsVerifier, reviewsProfileReader)
	reviewsHandler := reviews.NewHandler(reviewsSvc)

	noticesHandler := notices.NewAdminHandler(notices.NewAdminRepository(db.DB()))
	apiServer, err := server.New(cfg.Server, db, authHandler, adminHandler, catalogHandler, dropsHandler, ordersHandler, customerHandler, reviewsHandler, documentsHandler, courierHandler, noticesHandler, jwtManager, authSvc)
	if err != nil {
		slog.Error("configure server", "error", err)
		os.Exit(1)
	}

	slog.Info("server starting", "port", cfg.Server.Port)

	// Create a done channel to signal when the shutdown is complete
	done := make(chan bool, 1)

	// Run graceful shutdown in a separate goroutine
	go gracefulShutdown(apiServer, done)

	err = apiServer.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		panic(fmt.Sprintf("http server error: %s", err))
	}

	// Wait for the graceful shutdown to complete
	<-done
	slog.Info("graceful shutdown complete")
}

func newSentryLogger(jsonHandler slog.Handler, ctx context.Context) *slog.Logger {
	sentryHandler := sentryslog.Option{
		LogLevel:    []slog.Level{slog.LevelInfo, slog.LevelWarn, slog.LevelError, sentryslog.LevelFatal},
		AddSource:   true,
		ReplaceAttr: redactSentryLogAttr,
	}.NewSentryHandler(ctx)
	return slog.New(slog.NewMultiHandler(jsonHandler, sentryHandler))
}

func redactSentryLogAttr(_ []string, attr slog.Attr) slog.Attr {
	switch attr.Key {
	case "otp", "phone", "destination":
		return slog.Attr{}
	default:
		return attr
	}
}
