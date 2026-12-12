package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"AlsaMedic-Api/src/core/config"
	"AlsaMedic-Api/src/core/database"
	"AlsaMedic-Api/src/core/docs"
	"AlsaMedic-Api/src/core/middleware"
	"AlsaMedic-Api/src/core/security"
	authinfrastructure "AlsaMedic-Api/src/features/auth/infrastructure"
	bankinfrastructure "AlsaMedic-Api/src/features/bank/infrastructure"
	clientinfrastructure "AlsaMedic-Api/src/features/clients/infrastructure"
	creditinfrastructure "AlsaMedic-Api/src/features/credits/infrastructure"
	dashboardinfrastructure "AlsaMedic-Api/src/features/dashboard/infrastructure"
	inventoryinfrastructure "AlsaMedic-Api/src/features/inventory/infrastructure"
	migrationinfrastructure "AlsaMedic-Api/src/features/migrations/infrastructure"
	notificationinfrastructure "AlsaMedic-Api/src/features/notifications/infrastructure"
	peopleinfrastructure "AlsaMedic-Api/src/features/peoples/infrastructure"
	projectinfrastructure "AlsaMedic-Api/src/features/projects/infrastructure"
	purchaseinfrastructure "AlsaMedic-Api/src/features/purchases/infrastructure"
	quotationinfrastructure "AlsaMedic-Api/src/features/quotations/infrastructure"
	reportsinfrastructure "AlsaMedic-Api/src/features/reports/infrastructure"
	saleinfrastructure "AlsaMedic-Api/src/features/sales/infrastructure"
	settingsinfrastructure "AlsaMedic-Api/src/features/settings/infrastructure"
	supplierinfrastructure "AlsaMedic-Api/src/features/suppliers/infrastructure"
	taxesinfrastructure "AlsaMedic-Api/src/features/taxes/infrastructure"
	transactioninfrastructure "AlsaMedic-Api/src/features/transactions/infrastructure"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx := context.Background()
	pool, err := database.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool); err != nil {
		log.Fatalf("migraciones: %v", err)
	}

	router := gin.Default()
	router.Use(middleware.CORS(cfg.CORSAllowedOrigins))
	api := router.Group("/api/v1")
	jwtManager := security.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiration)
	sameSite := security.ParseSameSite(cfg.CookieSameSite)
	if sameSite == http.SameSiteNoneMode && !cfg.CookieSecure {
		log.Fatalf("config: AUTH_COOKIE_SAMESITE=none exige AUTH_COOKIE_SECURE=true")
	}
	jwtManager.SetCookieSettings(security.CookieSettings{
		Secure:         cfg.CookieSecure,
		SameSite:       sameSite,
		Domain:         cfg.CookieDomain,
		AllowedOrigins: cfg.CORSAllowedOrigins,
	})
	jwtMiddleware := security.JWTMiddleware(jwtManager)
	// Primero: instala el reparto en vivo para las rutas que se registren después.
	notificationinfrastructure.RegisterNotificationDependencies(ctx, api, pool, jwtMiddleware, cfg.CORSAllowedOrigins)
	usersEmpty := func(ctx context.Context) (bool, error) {
		var empty bool
		err := pool.QueryRow(ctx, `SELECT NOT EXISTS (SELECT 1 FROM users)`).Scan(&empty)

		return empty, err
	}
	bootstrapGuard := security.BootstrapGuard(jwtMiddleware, usersEmpty)
	authinfrastructure.RegisterAuthDependencies(api, pool, jwtManager, bootstrapGuard)
	peopleinfrastructure.RegisterPeopleDependencies(api, pool, jwtMiddleware, bootstrapGuard)
	clientinfrastructure.RegisterClientDependencies(api, pool, security.JWTMiddleware(jwtManager))
	projectinfrastructure.RegisterProjectDependencies(api, pool, security.JWTMiddleware(jwtManager))
	inventoryinfrastructure.RegisterInventoryDependencies(api, pool, security.JWTMiddleware(jwtManager))
	quotationinfrastructure.RegisterQuotationDependencies(api, pool, security.JWTMiddleware(jwtManager))
	saleinfrastructure.RegisterSaleDependencies(api, pool, security.JWTMiddleware(jwtManager))
	transactioninfrastructure.RegisterTransactionDependencies(api, pool, security.JWTMiddleware(jwtManager))
	purchaseinfrastructure.RegisterPurchaseDependencies(api, pool, security.JWTMiddleware(jwtManager))
	creditinfrastructure.RegisterCreditDependencies(api, pool, security.JWTMiddleware(jwtManager))
	settingsinfrastructure.RegisterSettingsDependencies(api, pool, security.JWTMiddleware(jwtManager))
	taxesinfrastructure.RegisterTaxesDependencies(api, pool, security.JWTMiddleware(jwtManager))
	bankinfrastructure.RegisterBankDependencies(api, pool, security.JWTMiddleware(jwtManager))
	reportsinfrastructure.RegisterReportsDependencies(api, pool, security.JWTMiddleware(jwtManager))
	dashboardinfrastructure.RegisterDashboardDependencies(api, pool, security.JWTMiddleware(jwtManager))
	supplierinfrastructure.RegisterSupplierDependencies(api, pool, security.JWTMiddleware(jwtManager))
	// Puede borrar los datos del negocio (replace=true): se apaga con MIGRATIONS_ENABLED=false al terminar de migrar.
	if cfg.MigrationsEnabled {
		migrationinfrastructure.RegisterMigrationDependencies(api, pool, security.JWTMiddleware(jwtManager))
	}

	if cfg.DocsEnabled {
		docs.Register(router, docs.Options{
			Title:       "Alsa Medic API",
			Version:     "1.0.0",
			Description: "API de Alsa Medic. Inicia sesión con POST /auth/login, copia el `token` y pégalo en **Authorize** para probar las rutas protegidas.",
		})
	}

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
