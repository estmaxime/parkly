package http_server

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type UserHandler interface {
	RegisterUser(c echo.Context) error
	LoginUser(c echo.Context) error
	DeleteUserAccount(c echo.Context) error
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

type handlerAbs interface {
	ParkingHandler
	ParkingPhotoHandler
}

type Router struct {
	handler handlerAbs
	e       *echo.Echo
}

func NewRouter(handler handlerAbs) *Router {
	e := echo.New()
	//e.Validator = newCustomValidator()

	r := &Router{
		e:       e,
		handler: handler,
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

func (r *Router) initParkingRoutes(api *echo.Group) {
	g := api.Group("/parkings")

	g.GET("", r.handler.GetExploreParkings)
	g.GET("/:id", r.handler.GetPublicParkingDetails)
	g.POST("", r.handler.CreateParkingListing)

	owner := g.Group("/owner/:owner_id")
	owner.GET("", r.handler.ListOwnerParkings)
	owner.GET("/:id", r.handler.GetOwnerParkingDetails)
	owner.PATCH("/:id/details", r.handler.UpdateParkingDetails)
	owner.PATCH("/:id/location", r.handler.UpdateParkingLocation)
	owner.PATCH("/:id/pricing", r.handler.UpdateParkingPricing)
	owner.PATCH("/:id/rules", r.handler.UpdateParkingRules)
	owner.PATCH("/:id/publish", r.handler.PublishParking)
}

func (r *Router) initParkingPhotoRoutes(api *echo.Group) {
	g := api.Group("/parkings/:parking_id/photos")

	g.POST("", r.handler.AddParkingPhoto)
	g.POST("/owner/:owner_id", r.handler.AddParkingPhoto)

	g.PATCH("/:photo_id", r.handler.UpdateParkingPhoto)
	g.PATCH("/:photo_id/owner/:owner_id", r.handler.UpdateParkingPhoto)

	g.DELETE("/:photo_id", r.handler.DeleteParkingPhoto)
	g.DELETE("/:photo_id/owner/:owner_id", r.handler.DeleteParkingPhoto)
}
