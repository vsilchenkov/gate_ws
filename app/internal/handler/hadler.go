package handler

import (
	"context"
	"fmt"
	"gate_ws/app/internal/config"
	"gate_ws/app/internal/lib/caching"
	"gate_ws/app/internal/lib/logging"
	"gate_ws/app/internal/models"
	"gate_ws/app/internal/storage/repository"
	"gate_ws/docs"
	"os"

	"github.com/getsentry/sentry-go"
	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jinzhu/copier"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	vslogging "github.com/vsilchenkov/logging"
)

type Handler struct {
	ctx      context.Context
	services models.Services
	store    repository.Repositorer
	upgrader models.Upgrader
	cacher   caching.Cacher
	config   *config.Config
	logger   logging.Logger
}

func New(ctx context.Context,
	service models.Services,
	store repository.Repositorer,
	upgrader models.Upgrader,
	casher caching.Cacher,
	c *config.Config,
	logger logging.Logger) *Handler {

	return &Handler{
		ctx:      ctx,
		services: service,
		store:    store,
		upgrader: upgrader,
		cacher:   casher,
		config:   c,
		logger:   logger}
}

func (h *Handler) Init() *gin.Engine {

	docs.SwaggerInfo.Title = fmt.Sprintf("%s %s", h.config.StringFileInfo.ProductName, h.config.Sentry.Environment)
	docs.SwaggerInfo.Host = "localhost:" + h.config.Server.Port
	docs.SwaggerInfo.BasePath = "/"

	debug := h.config.UseDebug()
	if !debug {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())

	if debug {
		router.Use(cors.New(cors.Config{
			AllowOrigins: []string{"*"},
			AllowMethods: []string{"*"},
			AllowHeaders: []string{"*"},
		}))
		router.Use(h.loggerMW())
	} else {
		if h.config.Interactive {
			router.Use(gin.Logger())
		}
	}

	if h.config.Sentry.Use {
		router.Use(h.sentryMW())
	}

	router.GET("/", h.swagger)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := router.Group("/api")
	api.GET("/", h.swagger)
	{
		gate := api.Group("/gate", h.basicAuthMW())
		{
			gate.POST("/sendMessage", h.sendMessage)
		}
	}
	{
		users := api.Group("/users", h.basicAuthMW())
		{
			users.POST("/createUser", h.createUser)
			users.POST("/changeUserPassword", h.changeUserPassword)
		}
	}

	wsGroup := router.Group("/ws")
	{
		wsGroup.POST("/auth", h.basicAuthMW(), h.authorization)
		wsGroup.GET("/ping", h.ping)
		wsGroup.GET("/conn", h.authMW(), h.connection)

		wsGroupApi := wsGroup.Group("/api", h.authMW())
		{
			wsGroupApi.POST("/setCache", h.SetCache)
			wsGroupApi.POST("/getCache", h.GetCache)
		}
	}

	return router

}

func (h *Handler) loggerMW() gin.HandlerFunc {

	var out *os.File
	out = os.Stdout

	settngs := h.config
	if settngs.Log.OutputInFile {
		fileName := "api.log"
		file, err := vslogging.GetOutputLogFile(settngs.WorkingDir, settngs.Log.Dir, fileName)
		if err == nil {
			out = file
		} else {
			h.logger.Error("Не удалось открыть файл логов, используется стандартный stderr",
				h.logger.Str("name", fileName),
				h.logger.Err(err))
		}
	}

	custumlogger := gin.LoggerWithWriter(out)
	return custumlogger
}

func (h *Handler) sentryMW() gin.HandlerFunc {

	sentryConfig := &vslogging.SentryConfig{}
	copier.Copy(sentryConfig, h.config.Option)
	copier.Copy(sentryConfig, h.config.Sentry)

	if err := sentry.Init(vslogging.SentryClientOptions(sentryConfig)); err != nil {
		h.logger.Error("Sentry initialization failed",
			h.logger.Err(err))
	}

	return sentrygin.New(sentrygin.Options{
		Repanic: true,
	})
}
