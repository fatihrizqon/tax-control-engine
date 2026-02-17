package config

import (
	"github.com/fatihrizqon/tax-control-engine/internal/adapter"
	"github.com/fatihrizqon/tax-control-engine/internal/delivery/handler"
	"github.com/fatihrizqon/tax-control-engine/internal/delivery/http/middleware"
	"github.com/fatihrizqon/tax-control-engine/internal/delivery/http/route"
	"github.com/fatihrizqon/tax-control-engine/internal/repository"
	"github.com/fatihrizqon/tax-control-engine/internal/service"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	Cors     *CORSConfig
	DB       *gorm.DB
	App      *fiber.App
	Log      *logrus.Logger
	Validate *validator.Validate
	Config   *viper.Viper
	JWT      *JWTService
}

func Bootstrap(config *BootstrapConfig) {
	// Register CORS middleware
	config.App.Use(config.Cors.Handler())

	// Initialize repositories
	userRepository := repository.NewUserRepository(config.DB)
	authRepository := repository.NewAuthRepository(config.DB)
	tokenRepository := repository.NewTokenRepository(config.DB)

	// Initialize adapter
	excelAdapter := adapter.NewExcelTrialBalanceAdapter()
	// Initialize services
	userService := service.NewUserService(userRepository, config.Validate)
	authService := service.NewAuthService(authRepository, tokenRepository, config.Validate)
	taxProjectionService := service.NewTaxProjectionService()
	// Initialize handlers
	userHandler := handler.NewUserHandler(userService)
	authHandler := handler.NewAuthHandler(authService)
	taxProjectionHandler := handler.NewTaxProjectionHandler(taxProjectionService, excelAdapter)

	// Setup middleware
	authMiddleware := middleware.NewAuth(tokenRepository)

	routeConfig := route.RouteConfig{
		App:                  config.App,
		UserHandler:          userHandler,
		AuthHandler:          authHandler,
		TaxProjectionHandler: taxProjectionHandler,
		AuthMiddleware:       authMiddleware,
	}

	routeConfig.Setup()
}
