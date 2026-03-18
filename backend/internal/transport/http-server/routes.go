package http_server

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type UserHandler interface {
	RegisterUser(c echo.Context) error
	LoginUser(c echo.Context) error
	DeleteUserAccount(c echo.Context) error
	GetAllUsers(c echo.Context) error
	GetUserByID(c echo.Context) error
	UpdateName(c echo.Context) error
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
	e                   *echo.Echo
}

func NewRouter(userHandler UserHandler, parkingHandler ParkingHandler, parkingPhotoHandler ParkingPhotoHandler) *Router {
	e := echo.New()
	//e.Validator = newCustomValidator()

	r := &Router{
		e:                   e,
		userHandler:         userHandler,
		parkingHandler:      parkingHandler,
		parkingPhotoHandler: parkingPhotoHandler,
	}

	r.initRoutes()
	return r
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.e.ServeHTTP(w, req)
}

func (r *Router) initRoutes() {
	api := r.e.Group("/api")
	r.initParkingRoutes(api)
	r.initParkingPhotoRoutes(api)
}

func (r *Router) initUserRoutes(api *echo.Group) {
	g := api.Group("/users")

	g.POST("/register", r.userHandler.RegisterUser)
	g.POST("/login", r.userHandler.LoginUser)
	g.DELETE("/delete", r.userHandler.DeleteUserAccount)
}

func (r *Router) initParkingRoutes(api *echo.Group) {
	g := api.Group("/parkings")

	g.GET("", r.parkingHandler.GetExploreParkings)
	g.GET("/:id", r.parkingHandler.GetPublicParkingDetails)
	g.POST("", r.parkingHandler.CreateParkingListing)

	owner := g.Group("/owner/:owner_id")
	owner.GET("", r.parkingHandler.ListOwnerParkings)
	owner.GET("/:id", r.parkingHandler.GetOwnerParkingDetails)
	owner.PATCH("/:id/details", r.parkingHandler.UpdateParkingDetails)
	owner.PATCH("/:id/location", r.parkingHandler.UpdateParkingLocation)
	owner.PATCH("/:id/pricing", r.parkingHandler.UpdateParkingPricing)
	owner.PATCH("/:id/rules", r.parkingHandler.UpdateParkingRules)
	owner.PATCH("/:id/publish", r.parkingHandler.PublishParking)
}

func (r *Router) initParkingPhotoRoutes(api *echo.Group) {
	g := api.Group("/parkings/:parking_id/photos")

	g.POST("", r.parkingPhotoHandler.AddParkingPhoto)
	g.POST("/owner/:owner_id", r.parkingPhotoHandler.AddParkingPhoto)

	g.PATCH("/:photo_id", r.parkingPhotoHandler.UpdateParkingPhoto)
	g.PATCH("/:photo_id/owner/:owner_id", r.parkingPhotoHandler.UpdateParkingPhoto)

	g.DELETE("/:photo_id", r.parkingPhotoHandler.DeleteParkingPhoto)
	g.DELETE("/:photo_id/owner/:owner_id", r.parkingPhotoHandler.DeleteParkingPhoto)
}
