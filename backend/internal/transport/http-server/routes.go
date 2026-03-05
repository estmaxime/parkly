package http_server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type ParkingHandler interface {
	GetExploreParkings(c echo.Context) error
	GetPublicParkingDetails(c echo.Context) error
	CreateParkingListing(c echo.Context) error
	ListOwnerParkings(c echo.Context) error
	GetOwnerParkingDetails(c echo.Context) error
	UpdateParkingDetails(c echo.Context) error
	UpdateParkingLocation(c echo.Context) error
	UpdateParkingPricing(c echo.Context) error
	UpdateParkingRules(c echo.Context) error
	PublishParking(c echo.Context) error
}

type ParkingPhotoHandler interface {
	AddParkingPhoto(c echo.Context) error
	UpdateParkingPhoto(c echo.Context) error
	DeleteParkingPhoto(c echo.Context) error
}

type handlerAbs interface {
	ParkingHandler
	ParkingPhotoHandler
}

type AppConfig struct {
	Host        string        `yaml:"serv_host" env-required:"true"`
	Port        string        `yaml:"serv_port" env-required:"true"`
	RWTimeout   time.Duration `yaml:"rw_timeout" env-required:"true"`
	IdleTimeout time.Duration `yaml:"idle_timeout" env-required:"true"`
}

type Router struct {
	Handler handlerAbs
	E       *echo.Echo
	config  AppConfig
	logger  *zap.Logger
	srv     *http.Server
}

func NewRouter(cfg AppConfig, handler handlerAbs, logger *zap.Logger) *Router {
	e := echo.New()

	addr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)
	srv := &http.Server{
		IdleTimeout:  cfg.IdleTimeout,
		ReadTimeout:  cfg.RWTimeout,
		WriteTimeout: cfg.RWTimeout,
		Addr:         addr,
	}

	r := &Router{
		E:       e,
		config:  cfg,
		logger:  logger,
		srv:     srv,
		Handler: handler,
	}

	r.initRoutes()

	return r
}

func (r *Router) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	if err := r.E.Shutdown(ctx); err != nil {
		r.logger.Error("server shutdown failed", zap.Error(err))
	}
}

func (r *Router) Run() {
	err := r.E.StartServer(r.srv)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		r.logger.Error("Failed server serving", zap.Error(err))
		return
	}
}

func (r *Router) initRoutes() {
	api := r.E.Group("/api")
	r.initParkingRoutes(api)
	r.initParkingPhotoRoutes(api)
}

func (r *Router) initParkingRoutes(api *echo.Group) {
	g := api.Group("/parkings")

	g.GET("", r.Handler.GetExploreParkings)
	g.GET("/:id", r.Handler.GetPublicParkingDetails)
	g.POST("", r.Handler.CreateParkingListing)

	owner := g.Group("/owner/:owner_id")
	owner.GET("", r.Handler.ListOwnerParkings)
	owner.GET("/:id", r.Handler.GetOwnerParkingDetails)
	owner.PATCH("/:id/details", r.Handler.UpdateParkingDetails)
	owner.PATCH("/:id/location", r.Handler.UpdateParkingLocation)
	owner.PATCH("/:id/pricing", r.Handler.UpdateParkingPricing)
	owner.PATCH("/:id/rules", r.Handler.UpdateParkingRules)
	owner.PATCH("/:id/publish", r.Handler.PublishParking)
}

func (r *Router) initParkingPhotoRoutes(api *echo.Group) {
	g := api.Group("/parkings/:parking_id/photos")

	g.POST("", r.Handler.AddParkingPhoto)
	g.POST("/owner/:owner_id", r.Handler.AddParkingPhoto)

	g.PATCH("/:photo_id", r.Handler.UpdateParkingPhoto)
	g.PATCH("/:photo_id/owner/:owner_id", r.Handler.UpdateParkingPhoto)

	g.DELETE("/:photo_id", r.Handler.DeleteParkingPhoto)
	g.DELETE("/:photo_id/owner/:owner_id", r.Handler.DeleteParkingPhoto)
}
