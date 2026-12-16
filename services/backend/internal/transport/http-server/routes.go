package http_server

import (
	"net/http"

	"github.com/PureTeamLead/parkly/internal/domain/entity"
	callsws "github.com/PureTeamLead/parkly/internal/transport/http-server/ws/calls"
	chatws "github.com/PureTeamLead/parkly/internal/transport/http-server/ws/chat"
	"github.com/PureTeamLead/parkly/pkg/validation"

	"github.com/PureTeamLead/parkly/internal/transport/http-server/middleware"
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
	AdminDeleteUser(c echo.Context) error
	CountUsers(c echo.Context) error
	GetAllUsers(c echo.Context) error
	GetUserByID(c echo.Context) error
	UpdateName(c echo.Context) error
	UpdateAvatar(c echo.Context) error
	CreateAvatarUploadURL(c echo.Context) error
	ConfirmAvatarUpload(c echo.Context) error
	GetAvatarDownloadURL(c echo.Context) error
	GetAvatarFile(c echo.Context) error
	UpdateUserRole(c echo.Context) error
}

type OAuthHandler interface {
	GoogleLogin(c echo.Context) error
}

type ParkingHandler interface {
	CreateParkingListing(c echo.Context) error
	CountParkings(c echo.Context) error
	GetSpot(c echo.Context) error               // public, for any authorized user
	ListParking(c echo.Context) error           // private, only for owner — minified (explore-style)
	ListOwnerParkingsFull(c echo.Context) error // private, only for owner — full details + stats
	ListExploreParking(c echo.Context) error    // used for explore page, public
	GetParking(c echo.Context) error            // private, only for owner.
	UpdateParkingDetails(c echo.Context) error
	UpdateParkingLocation(c echo.Context) error
	UpdateParkingPricing(c echo.Context) error
	UpdateParkingRules(c echo.Context) error
	DeleteParking(c echo.Context) error
	AdminDeleteParking(c echo.Context) error
}

type ParkingPhotoHandler interface {
	AddParkingPhoto(c echo.Context) error
	BulkUploadParkingPhotos(c echo.Context) error
	CreateParkingPhotoUploadURL(c echo.Context) error
	ConfirmParkingPhotoUpload(c echo.Context) error
	GetParkingPhotoDownloadURL(c echo.Context) error
	UpdateParkingPhoto(c echo.Context) error
	DeleteParkingPhoto(c echo.Context) error
	GetParkingPhotoFile(c echo.Context) error
	ReorderParkingPhotos(c echo.Context) error
}

type ReviewHandler interface {
	CreateReview(c echo.Context) error
	GetReviewByID(c echo.Context) error
	GetReviewsByParkingID(c echo.Context) error
	DeleteReview(c echo.Context) error
}

type PaymentHandler interface {
	CreatePayment(c echo.Context) error
	GetPayment(c echo.Context) error
	HandleWebhook(c echo.Context) error
}

type BookingHandler interface {
	CreateBooking(c echo.Context) error
	GetBookingByID(c echo.Context) error
	GetBookingsByUserID(c echo.Context) error
	GetBookingsByParkingID(c echo.Context) error
	GetAllBookings(c echo.Context) error
	DeleteBooking(c echo.Context) error
	CancelBooking(c echo.Context) error
	ChangeBookingStatus(c echo.Context) error
}

type ChatHandler interface {
	GetInbox(c echo.Context) error
	GetConversation(c echo.Context) error
	SendMessage(c echo.Context) error
	CreateConversation(c echo.Context) error
	DeleteConversationForAll(c echo.Context) error
	DeleteConversationForMe(c echo.Context) error
	DeleteMessage(c echo.Context) error
}

type NotificationHandler interface {
	RegisterPushToken(c echo.Context) error
	DeletePushToken(c echo.Context) error
}

type FileHandler interface {
	Upload(c echo.Context) error
	Download(c echo.Context) error
}

type HealthCheckHandler interface {
	Health(c echo.Context) error
	Ready(c echo.Context) error
}

type Router struct {
	parkingHandler      ParkingHandler
	parkingPhotoHandler ParkingPhotoHandler
	bookingHandler      BookingHandler
	chatHandler         ChatHandler
	chatWSServer        *chatws.Server
	callsWSServer       *callsws.Server
	paymentHandler      PaymentHandler
	userHandler         UserHandler
	oauthHandler        OAuthHandler
	reviewHandler       ReviewHandler
	notificationHandler NotificationHandler
	fileHandler         FileHandler
	healthHandler       HealthCheckHandler
	e                   *echo.Echo
	signingKey          []byte
	swaggerEnabled      bool
	openAPIDoc          func() string
	logger              *zap.Logger
	corsCfg             CORSConfig
}

type echoValidatorAdapter struct {
	validator validation.Validator
}

func (v *echoValidatorAdapter) Validate(i interface{}) error {
	return v.validator.Validate(i)
}

func NewRouter(
	userHandler UserHandler,
	oauthHandler OAuthHandler,
	parkingHandler ParkingHandler,
	parkingPhotoHandler ParkingPhotoHandler,
	reviewHandler ReviewHandler,
	bookingHandler BookingHandler,
	chatHandler ChatHandler,
	chatWSServer *chatws.Server,
	callsWSServer *callsws.Server,
	paymentHandler PaymentHandler,
	notificationHandler NotificationHandler,
	fileHandler FileHandler,
	healthHandler HealthCheckHandler,
	v validation.Validator,
	signingKey []byte,
	swaggerEnabled bool,
	openAPIDoc func() string,
	logger *zap.Logger,
	corsCfg CORSConfig,
) *Router {
	e := echo.New()
	if v != nil {
		e.Validator = &echoValidatorAdapter{validator: v}
	}

	r := &Router{
		e:                   e,
		userHandler:         userHandler,
		oauthHandler:        oauthHandler,
		parkingHandler:      parkingHandler,
		parkingPhotoHandler: parkingPhotoHandler,
		reviewHandler:       reviewHandler,
		bookingHandler:      bookingHandler,
		chatHandler:         chatHandler,
		chatWSServer:        chatWSServer,
		callsWSServer:       callsWSServer,
		paymentHandler:      paymentHandler,
		notificationHandler: notificationHandler,
		fileHandler:         fileHandler,
		healthHandler:       healthHandler,
		signingKey:          signingKey,
		swaggerEnabled:      swaggerEnabled,
		openAPIDoc:          openAPIDoc,
		logger:              logger,
		corsCfg:             corsCfg,
	}

	r.initRoutes()
	return r
}

func (r *Router) initHealthRoutes() {
	if r.healthHandler == nil {
		return
	}
	r.e.GET("/health", r.healthHandler.Health)
	r.e.GET("/ready", r.healthHandler.Ready)
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.e.ServeHTTP(w, req)
}

func (r *Router) initRoutes() {
	r.e.Use(echomiddleware.Recover())
	r.e.Use(echomiddleware.CORSWithConfig(echomiddleware.CORSConfig{
		AllowOrigins:     r.corsCfg.AllowedOrigins,
		AllowMethods:     r.corsCfg.AllowedMethods,
		AllowHeaders:     r.corsCfg.AllowedHeaders,
		ExposeHeaders:    r.corsCfg.ExposedHeaders,
		AllowCredentials: r.corsCfg.AllowCredentials,
		MaxAge:           r.corsCfg.MaxAgeSeconds,
	}))

	r.initHealthRoutes()

	api := r.e.Group("/api", middleware.IncludeLogger(r.logger), middleware.RequestID())

	r.initUserRoutes(api)
	r.initOAuthRoutes(api)
	r.initParkingRoutes(api)
	r.initParkingPhotoRoutes(api)
	r.initAdminRoutes(api)
	r.initReviewRoutes(api)
	r.initSwaggerRoutes(api)
	r.initBookingRoutes(api)
	r.initPaymentRoutes(api)
	r.initCallRoutes(api)
	r.initChatRoutes(api)
	r.initNotificationRoutes(api)
	r.initFileRoutes(api)
}

func (r *Router) initUserRoutes(api *echo.Group) {
	auth := api.Group("/auth")

	// Public auth endpoints
	auth.POST("/register", r.userHandler.RegisterUser)
	auth.POST("/login", r.userHandler.LoginUser)
	auth.POST("/refresh", r.userHandler.RefreshToken)
	auth.POST("/logout", r.userHandler.Logout)

	// Protected profile endpoints
	userManagementGroup := api.Group("/users", middleware.JWTAuth(r.signingKey, r.logger))
	userManagementGroup.GET("/:id", r.userHandler.GetUserByID)
	userManagementGroup.PATCH("/:id/name", r.userHandler.UpdateName)
	userManagementGroup.PATCH("/:id/avatar", r.userHandler.UpdateAvatar)
	userManagementGroup.POST("/:id/avatar/upload-url", r.userHandler.CreateAvatarUploadURL)
	userManagementGroup.POST("/:id/avatar/confirm", r.userHandler.ConfirmAvatarUpload)
	userManagementGroup.GET("/:id/avatar/url", r.userHandler.GetAvatarDownloadURL)
	userManagementGroup.GET("/:id/avatar/file", r.userHandler.GetAvatarFile)
	userManagementGroup.PATCH("/:id/role", r.userHandler.UpdateUserRole)
	userManagementGroup.DELETE("/:id", r.userHandler.DeleteUserAccount)
}

func (r *Router) initOAuthRoutes(api *echo.Group) {
	if r.oauthHandler == nil {
		return
	}

	g := api.Group("/oauth")
	g.POST("/google", r.oauthHandler.GoogleLogin)
}

func (r *Router) initParkingRoutes(api *echo.Group) {
	if r.parkingHandler == nil {
		return
	}

	g := api.Group("/parkings")

	// Public
	g.GET("", r.parkingHandler.ListExploreParking)
	g.GET("/:id", r.parkingHandler.GetSpot)

	// Protected (owner endpoints)
	auth := g.Group("", middleware.JWTAuth(r.signingKey, r.logger))
	auth.POST("", r.parkingHandler.CreateParkingListing)

	owner := auth.Group("/owner")
	owner.GET("", r.parkingHandler.ListParking)
	owner.GET("/full", r.parkingHandler.ListOwnerParkingsFull) // full details + stats
	owner.GET("/:parking_id", r.parkingHandler.GetParking)
	owner.PATCH("/:parking_id/details", r.parkingHandler.UpdateParkingDetails)
	owner.PATCH("/:parking_id/location", r.parkingHandler.UpdateParkingLocation)
	owner.PATCH("/:parking_id/pricing", r.parkingHandler.UpdateParkingPricing)
	owner.PATCH("/:parking_id/rules", r.parkingHandler.UpdateParkingRules)
	owner.DELETE("/:parking_id", r.parkingHandler.DeleteParking)
}

func (r *Router) initParkingPhotoRoutes(api *echo.Group) {
	if r.parkingPhotoHandler == nil {
		return
	}

	g := api.Group("/parkings/:parking_id/photos", middleware.JWTAuth(r.signingKey, r.logger))

	g.POST("", r.parkingPhotoHandler.AddParkingPhoto)
	g.POST("/bulk", r.parkingPhotoHandler.BulkUploadParkingPhotos)
	g.POST("/upload-url", r.parkingPhotoHandler.CreateParkingPhotoUploadURL)
	g.POST("/confirm", r.parkingPhotoHandler.ConfirmParkingPhotoUpload)
	g.PATCH("", r.parkingPhotoHandler.UpdateParkingPhoto)
	g.DELETE("", r.parkingPhotoHandler.DeleteParkingPhoto)
	g.PUT("/order", r.parkingPhotoHandler.ReorderParkingPhotos)

	photoURL := api.Group("/parking-photos", middleware.JWTAuth(r.signingKey, r.logger))
	photoURL.GET("/:photo_id/url", r.parkingPhotoHandler.GetParkingPhotoDownloadURL)
	photoURL.GET("/:photo_id/file", r.parkingPhotoHandler.GetParkingPhotoFile)
}

func (r *Router) initAdminRoutes(api *echo.Group) {
	admin := api.Group("/admin", middleware.JWTAuth(r.signingKey, r.logger), middleware.RequireRole(string(entity.AdminRole)))

	// users
	users := admin.Group("/users")
	users.GET("/count", r.userHandler.CountUsers)
	users.GET("", r.userHandler.GetAllUsers)
	users.DELETE("/:id", r.userHandler.AdminDeleteUser)

	parkings := admin.Group("/parkings")
	parkings.GET("/count", r.parkingHandler.CountParkings)
	parkings.DELETE("/:id", r.parkingHandler.AdminDeleteParking)

	bookings := admin.Group("/bookings")
	bookings.GET("", r.bookingHandler.GetAllBookings)
}

func (r *Router) initReviewRoutes(api *echo.Group) {
	g := api.Group("/reviews", middleware.JWTAuth(r.signingKey, r.logger))
	g.DELETE("/:id", r.reviewHandler.DeleteReview)
	g.GET("/:id", r.reviewHandler.GetReviewByID)
	g.GET("/parking/:parking_id", r.reviewHandler.GetReviewsByParkingID)
	g.POST("", r.reviewHandler.CreateReview)
}

func (r *Router) initBookingRoutes(api *echo.Group) {
	g := api.Group("/bookings", middleware.JWTAuth(r.signingKey, r.logger))
	g.POST("", r.bookingHandler.CreateBooking)
	g.GET("/user/:user_id", r.bookingHandler.GetBookingsByUserID)
	g.GET("/parking/:parking_id", r.bookingHandler.GetBookingsByParkingID)
	g.GET("/:id", r.bookingHandler.GetBookingByID)
	g.DELETE("/:id", r.bookingHandler.DeleteBooking)
	g.PATCH("/:id/cancel", r.bookingHandler.CancelBooking)
	g.PATCH("/:id/status", r.bookingHandler.ChangeBookingStatus)
}

func (r *Router) initPaymentRoutes(api *echo.Group) {
	api.POST("/webhooks/stripe", r.paymentHandler.HandleWebhook)

	g := api.Group("/payments", middleware.JWTAuth(r.signingKey, r.logger))
	g.POST("", r.paymentHandler.CreatePayment)
	g.GET("/:id", r.paymentHandler.GetPayment)
}

func (r *Router) initCallRoutes(api *echo.Group) {
	if r.callsWSServer == nil {
		return
	}

	r.callsWSServer.InitEndpoint(api)

	g := api.Group("/calls", middleware.JWTAuth(r.signingKey, r.logger))
	g.GET("/ice-servers", r.callsWSServer.GetICEServers)
}

func (r *Router) initChatRoutes(api *echo.Group) {
	r.chatWSServer.InitEndpoint(api)

	g := api.Group("/chat", middleware.JWTAuth(r.signingKey, r.logger))
	g.GET("/inbox", r.chatHandler.GetInbox)
	g.POST("/conversations", r.chatHandler.CreateConversation)
	g.GET("/conversations/:conversation_id", r.chatHandler.GetConversation)
	g.POST("/conversations/:conversation_id/messages", r.chatHandler.SendMessage)
	g.DELETE("/conversations/:conversation_id", r.chatHandler.DeleteConversationForAll)
	g.DELETE("/conversations/:conversation_id/me", r.chatHandler.DeleteConversationForMe)
	g.DELETE("/messages/:message_id", r.chatHandler.DeleteMessage)
}

func (r *Router) initNotificationRoutes(api *echo.Group) {
	if r.notificationHandler == nil {
		return
	}

	g := api.Group("/notifications", middleware.JWTAuth(r.signingKey, r.logger))
	g.POST("/push-tokens", r.notificationHandler.RegisterPushToken)
	g.DELETE("/push-tokens", r.notificationHandler.DeletePushToken)
}

func (r *Router) initFileRoutes(api *echo.Group) {
	if r.fileHandler == nil {
		return
	}

	g := api.Group("/files", middleware.JWTAuth(r.signingKey, r.logger))
	g.POST("", r.fileHandler.Upload)
	g.GET("/:file_id", r.fileHandler.Download)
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
