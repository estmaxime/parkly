package http_server

import (
	"net/http"

	"github.com/PureTeamLead/parkly/internal/domain/entities"

	"github.com/PureTeamLead/parkly/internal/transport/http-server/middleware"
	"github.com/PureTeamLead/parkly/pkg/validation"
	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	"go.uber.org/zap"
)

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
	DeleteParking(c echo.Context) error
}

type ParkingPhotoHandler interface {
	AddParkingPhoto(c echo.Context) error
	UpdateParkingPhoto(c echo.Context) error
	DeleteParkingPhoto(c echo.Context) error
}

type ReviewHandler interface {
	CreateReview(c echo.Context) error
	GetReviewByID(c echo.Context) error
	GetReviewsByParkingID(c echo.Context) error
	DeleteReview(c echo.Context) error
}

type Router struct {
	parkingHandler      ParkingHandler
	parkingPhotoHandler ParkingPhotoHandler
	userHandler         UserHandler
	oauthHandler        OAuthHandlerInterface
	reviewHandler       ReviewHandler
	e                   *echo.Echo
	signingKey          []byte
	swaggerEnabled      bool
	openAPIDoc          func() string
	logger              *zap.Logger
}

type echoValidatorAdapter struct {
	validator validation.Validator
}

func (v *echoValidatorAdapter) Validate(i interface{}) error {
	return v.validator.Validate(i)
}

func NewRouter(
	userHandler UserHandler,
	oauthHandler OAuthHandlerInterface,
	parkingHandler ParkingHandler,
	parkingPhotoHandler ParkingPhotoHandler,
	reviewHandler ReviewHandler,
	signingKey []byte,
	validator validation.Validator,
	swaggerEnabled bool,
	openAPIDoc func() string,
	logger *zap.Logger,
) *Router {
	e := echo.New()
	if validator != nil {
		e.Validator = &echoValidatorAdapter{validator: validator}
	}

	r := &Router{
		e:                   e,
		userHandler:         userHandler,
		oauthHandler:        oauthHandler,
		parkingHandler:      parkingHandler,
		parkingPhotoHandler: parkingPhotoHandler,
		reviewHandler:       reviewHandler,
		signingKey:          signingKey,
		swaggerEnabled:      swaggerEnabled,
		openAPIDoc:          openAPIDoc,
		logger:              logger,
	}

	r.initRoutes()
	return r
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.e.ServeHTTP(w, req)
}

func (r *Router) initRoutes() {
	r.e.Use(echomiddleware.Recover())
	api := r.e.Group("/api", middleware.IncludeLogger(r.logger), middleware.RequestID())

	r.initUserRoutes(api)
	r.initOAuthRoutes(api)
	r.initParkingRoutes(api)
	r.initParkingPhotoRoutes(api)
	r.initAdminRoutes(api)
	r.initReviewRoutes(api)
	r.initSwaggerRoutes(api)
}

func (r *Router) initUserRoutes(api *echo.Group) {
	publicUserGroup := api.Group("")

	// Public
	publicUserGroup.POST("/register", r.userHandler.RegisterUser)
	publicUserGroup.POST("/login", r.userHandler.LoginUser)
	publicUserGroup.POST("/refresh", r.userHandler.RefreshToken)
	publicUserGroup.POST("/logout", r.userHandler.Logout)

	// Protected
	userManagementGroup := api.Group("/users", middleware.JWTAuth(r.signingKey, r.logger))
	userManagementGroup.GET("/:id", r.userHandler.GetUserByID)
	userManagementGroup.PATCH("/name", r.userHandler.UpdateName)
	userManagementGroup.DELETE("/:id", r.userHandler.DeleteUserAccount)
}

func (r *Router) initOAuthRoutes(api *echo.Group) {
	if r.oauthHandler == nil {
		return
	}

	g := api.Group("/oauth")
	g.GET("/google", r.oauthHandler.GoogleLogin)
	g.GET("/google/callback", r.oauthHandler.GoogleCallback)
}

func (r *Router) initParkingRoutes(api *echo.Group) {
	if r.parkingHandler == nil {
		return
	}

	g := api.Group("/parkings")

	// Public
	g.GET("", r.parkingHandler.GetExploreParkings)
	g.GET("/:id", r.parkingHandler.GetPublicParkingDetails)

	// Protected (owner endpoints)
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

func (r *Router) initParkingPhotoRoutes(parkings *echo.Group) {
	if r.parkingPhotoHandler == nil {
		return
	}

	g := parkings.Group("/parkings/:parking_id/photos", middleware.JWTAuth(r.signingKey, r.logger))

	g.POST("", r.parkingPhotoHandler.AddParkingPhoto)
	g.PATCH("/:photo_id", r.parkingPhotoHandler.UpdateParkingPhoto)
	g.DELETE("/:photo_id", r.parkingPhotoHandler.DeleteParkingPhoto)
}

func (r *Router) initAdminRoutes(api *echo.Group) {
	admin := api.Group("/admin", middleware.JWTAuth(r.signingKey, r.logger), middleware.RequireRole(string(entities.AdminRole)))

	// users
	users := admin.Group("/users")
	users.GET("", r.userHandler.GetAllUsers)
	users.DELETE("/:id", r.userHandler.DeleteUserAccount)

	parkings := admin.Group("/parkings")
	parkings.DELETE("/:id", r.parkingHandler.DeleteParking)
}

func (r *Router) initReviewRoutes(api *echo.Group) {
	if r.reviewHandler == nil {
		return
	}

	g := api.Group("/reviews", middleware.JWTAuth(r.signingKey, r.logger))
	g.DELETE("/:id", r.reviewHandler.DeleteReview)
	g.GET("/:id", r.reviewHandler.GetReviewByID)
	g.GET("/parking/:parking_id", r.reviewHandler.GetReviewsByParkingID)
	g.POST("", r.reviewHandler.CreateReview)
}

func (r *Router) initSwaggerRoutes(api *echo.Group) {
	if !r.swaggerEnabled || r.openAPIDoc == nil {
		return
	}

	api.GET("/openapi.json", func(c echo.Context) error {
		return c.Blob(http.StatusOK, echo.MIMEApplicationJSONCharsetUTF8, []byte(r.openAPIDoc()))
	})

	api.GET("/swagger/*", echoSwagger.EchoWrapHandlerV3(echoSwagger.URL("/api/openapi.json")))
}
