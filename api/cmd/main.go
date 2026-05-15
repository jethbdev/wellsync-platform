package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jethbdev/speck-api/internal/access"
	"github.com/jethbdev/speck-api/internal/auth"
	"github.com/jethbdev/speck-api/internal/config"
	"github.com/jethbdev/speck-api/internal/conversation"
	"github.com/jethbdev/speck-api/internal/database"
	"github.com/jethbdev/speck-api/internal/email"
	"github.com/jethbdev/speck-api/internal/notification"
	"github.com/jethbdev/speck-api/internal/project"
	"github.com/jethbdev/speck-api/internal/testcase"
	"github.com/jethbdev/speck-api/internal/testrun"
	"github.com/jethbdev/speck-api/internal/testsuite"
	"github.com/jethbdev/speck-api/internal/user"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/jethbdev/speck-api/cmd/docs"
)

// @title       Speck API
// @version     1.0
// @description HTTP API for Speck.
// @BasePath    /api/v1
//
// @tag.name comments
// @tag.description Test case comments (requires project membership).
//
// @tag.name conversations-ai-agent
// @tag.description AI agent — Per-user threads, tool calls, and Anthropic streaming.
//
// @tag.name conversations-project-chat
// @tag.description Project chat — Shared CHAT-type conversation for all project members.
func main() {
	if os.Getenv("APP_ENV") != "production" {
		_ = godotenv.Load()
	}

	cfg := config.Load()

	db, err := database.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatal(err)
	}

	roleResolver := access.NewGormRoleResolver(db)
	emailSender := email.NewSMTPSender(cfg)

	userRepo := user.NewRepository(db)
	userSvc := user.NewService(userRepo)
	userHandler := user.NewHandler(userSvc)

	authSvc := auth.NewService(userRepo, cfg.JWTSecret)
	authHandler := auth.NewHandler(authSvc)

	projectRepo := project.NewRepository(db)
	projectSvc := project.NewService(projectRepo, roleResolver, emailSender)
	projectHandler := project.NewHandler(projectSvc)

	testSuiteRepo := testsuite.NewRepository(db)
	testSuiteSvc := testsuite.NewService(testSuiteRepo, roleResolver)
	testSuiteHandler := testsuite.NewHandler(testSuiteSvc)

	testCaseRepo := testcase.NewRepository(db)
	testCaseSvc := testcase.NewService(testCaseRepo, roleResolver)
	testCaseHandler := testcase.NewHandler(testCaseSvc)

	testRunRepo := testrun.NewRepository(db)
	testRunSvc := testrun.NewService(testRunRepo, roleResolver)
	testRunHandler := testrun.NewHandler(testRunSvc)

	conversationRepo := conversation.NewRepository(db)
	conversationSvc := conversation.NewService(conversationRepo, roleResolver)
	conversationHandler := conversation.NewHandler(conversationSvc)

	notificationRepo := notification.NewRepository(db)
	notificationSvc := notification.NewService(notificationRepo)
	notificationHandler := notification.NewHandler(notificationSvc)

	app := gin.Default()

	app.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Handlers use ctx.Request.Context() so cancellation, deadlines, and values from
	// upstream middleware (e.g. request ID, JWT claims) flow into services and GORM.
	// v1.GET("/", healthCheckEndpoint)

	api := app.Group("/api/v1")

	// Public routes (no auth required)
	public := api.Group("")
	public.GET("/", healthCheckEndpoint)
	authHandler.RegisterRoutes(public)
	
	// Protected routes (auth required)
	protected := api.Group("")
	protected.Use(auth.AuthMiddleware(cfg.JWTSecret))

	userHandler.RegisterRoutes(protected)
	projectHandler.RegisterRoutes(protected)
	testSuiteHandler.RegisterRoutes(protected)
	testCaseHandler.RegisterRoutes(protected)
	testRunHandler.RegisterRoutes(protected)
	conversationHandler.RegisterRoutes(protected)
	notificationHandler.RegisterRoutes(protected)

	app.Run(fmt.Sprintf(":%v", cfg.Port))
}

// @Summary      Health check
// @Description  Returns OK when the API process is alive.
// @Tags         system
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       / [get]
func healthCheckEndpoint(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
