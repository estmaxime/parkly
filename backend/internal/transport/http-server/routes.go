package http_server

import (
	"net/http"

	"github.com/PureTeamLead/parkly/internal/transport/http-server/middleware"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// TODO: add protection for GetAllUsers endpoint

type UserHandler interface {
	RegisterUser(c echo.Context) error
	LoginUser(c echo.Context) error
	RefreshToken(c echo.Context) error
	Logout(c echo.Context) error
	DeleteUserAccount(c echo.Context) error
	GetAllUsers(c echo.Context) error
	GetUserByID(c echo.Context) error
	UpdateName(c echo.Context) error
}

type OAuthHandlerInterface interface {
	GoogleLogin(c echo.Context) error
	GoogleCallback(c echo.Context) error
}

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

type Router struct {
	parkingHandler      ParkingHandler
	parkingPhotoHandler ParkingPhotoHandler
	userHandler         UserHandler
	oauthHandler        OAuthHandlerInterface
	e                   *echo.Echo
	signingKey          []byte
	logger              *zap.Logger
}

func NewRouter(
	userHandler UserHandler,
	oauthHandler OAuthHandlerInterface,
	parkingHandler ParkingHandler,
	parkingPhotoHandler ParkingPhotoHandler,
	signingKey []byte,
	logger *zap.Logger,
) *Router {
	e := echo.New()

	r := &Router{
		e:                   e,
		userHandler:         userHandler,
		oauthHandler:        oauthHandler,
		parkingHandler:      parkingHandler,
		parkingPhotoHandler: parkingPhotoHandler,
		signingKey:          signingKey,
		logger:              logger,
	}

	r.initRoutes()
	return r
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.e.ServeHTTP(w, req)
}

func (r *Router) initRoutes() {
	api := r.e.Group("/api")

	r.initUserRoutes(api)
	r.initAuthRoutes(api)

	if r.parkingHandler != nil {
		r.initParkingRoutes(api)
	}
	if r.parkingPhotoHandler != nil {
		r.initParkingPhotoRoutes(api)
	}
}

func (r *Router) initUserRoutes(api *echo.Group) {
	g := api.Group("/users")

	// Public
	g.POST("/register", r.userHandler.RegisterUser)
	g.POST("/login", r.userHandler.LoginUser)
	g.POST("/refresh", r.userHandler.RefreshToken)
	g.POST("/logout", r.userHandler.Logout)

	// Protected
	auth := g.Group("", middleware.JWTAuth(r.signingKey, r.logger))
	auth.GET("", r.userHandler.GetAllUsers)
	auth.GET("/:id", r.userHandler.GetUserByID)
	auth.PATCH("/name", r.userHandler.UpdateName)
	auth.DELETE("/:id", r.userHandler.DeleteUserAccount)
}

func (r *Router) initAuthRoutes(api *echo.Group) {
	if r.oauthHandler == nil {
		return
	}

	g := api.Group("/auth")
	g.GET("/google", r.oauthHandler.GoogleLogin)
	g.GET("/google/callback", r.oauthHandler.GoogleCallback)
}

func (r *Router) initParkingRoutes(api *echo.Group) {
	g := api.Group("/parkings")

	// Public
	g.GET("", r.parkingHandler.GetExploreParkings)
	g.GET("/:id", r.parkingHandler.GetPublicParkingDetails)

	// Protected
	auth := g.Group("", middleware.JWTAuth(r.signingKey, r.logger))
	auth.POST("", r.parkingHandler.CreateParkingListing)

	owner := auth.Group("/owner/:owner_id")
	owner.GET("", r.parkingHandler.ListOwnerParkings)
	owner.GET("/:id", r.parkingHandler.GetOwnerParkingDetails)
	owner.PATCH("/:id/details", r.parkingHandler.UpdateParkingDetails)
	owner.PATCH("/:id/location", r.parkingHandler.UpdateParkingLocation)
	owner.PATCH("/:id/pricing", r.parkingHandler.UpdateParkingPricing)
	owner.PATCH("/:id/rules", r.parkingHandler.UpdateParkingRules)
	owner.PATCH("/:id/publish", r.parkingHandler.PublishParking)
}

func (r *Router) initParkingPhotoRoutes(api *echo.Group) {
	g := api.Group("/parkings/:parking_id/photos", middleware.JWTAuth(r.signingKey, r.logger))

	g.POST("", r.parkingPhotoHandler.AddParkingPhoto)
	g.PATCH("/:photo_id", r.parkingPhotoHandler.UpdateParkingPhoto)
	g.DELETE("/:photo_id", r.parkingPhotoHandler.DeleteParkingPhoto)
}
