package app

import (
	"github.com/emerarteaga/products-api/internal/config"
	"github.com/emerarteaga/products-api/internal/handler"
	customhttp "github.com/emerarteaga/products-api/internal/infra/http"
	"github.com/emerarteaga/products-api/internal/infra/security"
	"github.com/gin-gonic/gin"
)

// RouterDependencies holds all dependencies needed for the router
type RouterDependencies struct {
	ProductHandler   *handler.ProductHandler
	OrderHandler     *handler.OrderHandler
	ImageHandler     *handler.ImageHandler
	ParameterHandler *handler.ParameterHandler
	AuthHandler      *handler.AuthHandler
	UserHandler      *handler.UserHandler
	HealthHandler    *handler.HealthHandler
	JWTManager       *security.JWTManager
	Config           *config.Config
}

func SetupRouter(deps *RouterDependencies) *gin.Engine {
	router := gin.New()
	router.Use(customhttp.Recovery())
	router.Use(customhttp.Logger())
	router.Use(customhttp.CORS(deps.Config.CORS))
	router.Use(customhttp.RateLimitMiddleware(deps.Config.RateLimit))

	// ==================== Health Check Routes ====================
	router.GET("/health/live", deps.HealthHandler.Live)
	router.GET("/health/ready", deps.HealthHandler.Ready)
	// Backward compatibility - simple health check
	router.GET("/health", deps.HealthHandler.Live)

	v1 := router.Group("/api/v1")
	{
		// ==================== Auth Routes (Public) ====================
		auth := v1.Group("/auth")
		{
			// Login has additional auth-specific rate limiting
			auth.POST("/login", customhttp.AuthRateLimitMiddleware(deps.Config.RateLimit), deps.AuthHandler.Login)
			auth.POST("/refresh", deps.AuthHandler.RefreshToken)
			auth.POST("/logout", deps.AuthHandler.Logout)
			auth.POST("/forgot-password", deps.AuthHandler.ForgotPassword)
			auth.POST("/verify-otp", deps.AuthHandler.VerifyOTP)
			auth.POST("/reset-password", deps.AuthHandler.ResetPasswordWithEmail)
		}

		// ==================== Protected Auth Routes ====================
		authProtected := v1.Group("/auth")
		authProtected.Use(customhttp.AuthMiddleware(deps.JWTManager))
		{
			authProtected.GET("/me", deps.AuthHandler.GetMe)
			authProtected.POST("/change-password", deps.AuthHandler.ChangePassword)
			authProtected.GET("/sessions", deps.AuthHandler.GetSessions)
			authProtected.DELETE("/sessions/:id", deps.AuthHandler.RevokeSession)
			authProtected.DELETE("/sessions", deps.AuthHandler.RevokeAllSessions)
		}

		// ==================== Product Routes ====================
		// Public product routes (for customer-facing app)
		products := v1.Group("/products")
		{
			products.GET("/:id", deps.ProductHandler.GetByID)
			products.GET("/company/:company_id", deps.ProductHandler.GetByCompanyID)
			products.GET("/sale-point/:sale_point_id", deps.ProductHandler.GetBySalePointID)
		}

		// Protected product routes (for admin)
		productsProtected := v1.Group("/products")
		productsProtected.Use(customhttp.AuthMiddleware(deps.JWTManager))
		productsProtected.Use(customhttp.ManagerOrAboveMiddleware())
		{
			productsProtected.POST("", deps.ProductHandler.Create)
			productsProtected.PUT("/:id", deps.ProductHandler.Update)
			productsProtected.DELETE("/:id", deps.ProductHandler.Delete)
		}

		// ==================== Categories Routes ====================
		categories := v1.Group("/categories")
		{
			categories.GET("/company/:company_id", deps.ProductHandler.GetCategoriesByCompanyID)
			categories.GET("/sale-point/:sale_point_id", deps.ProductHandler.GetCategoriesBySalePointID)
		}

		// ==================== Order Routes ====================
		orders := v1.Group("/orders")
		{
			// Public routes
			orders.POST("", deps.OrderHandler.Create)
			orders.GET("/track/:code", deps.OrderHandler.Track)
		}

		// Protected order routes
		ordersProtected := v1.Group("/orders")
		ordersProtected.Use(customhttp.AuthMiddleware(deps.JWTManager))
		{
			// All authenticated users can view orders
			ordersProtected.GET("", deps.OrderHandler.GetAll)
			// IMPORTANT: Static routes MUST be defined BEFORE dynamic parameter routes
			// Otherwise Gin will interpret "metrics" as a :code parameter
			ordersProtected.GET("/metrics", deps.OrderHandler.GetMetrics)
			ordersProtected.GET("/:code", deps.OrderHandler.GetByCode)

			// Update order (status changes, etc.)
			ordersProtected.PATCH("", deps.OrderHandler.PartialUpdate)
			ordersProtected.PUT("", deps.OrderHandler.Modify)

			// Delivery-specific routes (delivery role only)
			ordersProtected.GET("/delivery/assigned", customhttp.RoleBasedMiddleware([]string{"delivery"}), deps.OrderHandler.GetAssignedOrders)
			ordersProtected.PATCH("/:code/verify-payment-delivery", customhttp.RoleBasedMiddleware([]string{"delivery"}), deps.OrderHandler.VerifyPaymentByDelivery)

			// Pickup orders (accessible by cashier and delivery)
			ordersProtected.GET("/pickup", customhttp.RoleBasedMiddleware([]string{"cashier", "delivery", "manager", "owner"}), deps.OrderHandler.GetPickupOrders)

			// Cashier-specific routes (cashier role only)
			ordersProtected.PATCH("/:code/verify-cash-received", customhttp.RoleBasedMiddleware([]string{"cashier", "manager", "owner"}), deps.OrderHandler.VerifyCashReceivedByCashier)
		}

		// ==================== Image Routes ====================
		// Public image routes (for customer payment receipts)
		imagesPublic := v1.Group("/images")
		{
			imagesPublic.POST("/upload-receipt", deps.ImageHandler.UploadPaymentReceipt)
		}

		// Protected image routes (for admin - general uploads)
		images := v1.Group("/images")
		images.Use(customhttp.AuthMiddleware(deps.JWTManager))
		images.Use(customhttp.ManagerOrAboveMiddleware())
		{
			images.POST("/upload", deps.ImageHandler.Upload)
			images.DELETE("", deps.ImageHandler.Delete)
		}

		// ==================== Parameter Routes ====================
		parameters := v1.Group("/parameters")
		{
			// Public read access
			parameters.GET("", deps.ParameterHandler.GetAll)
			parameters.GET("/:key", deps.ParameterHandler.GetByKey)
		}

		// Protected parameter routes (owner only)
		parametersProtected := v1.Group("/parameters")
		parametersProtected.Use(customhttp.AuthMiddleware(deps.JWTManager))
		parametersProtected.Use(customhttp.OwnerOnlyMiddleware())
		{
			parametersProtected.POST("", deps.ParameterHandler.Create)
			parametersProtected.PUT("/:key", deps.ParameterHandler.Update)
		}

		// ==================== User Routes ====================
		// Public user routes (registration)
		users := v1.Group("/users")
		{
			users.POST("/register", deps.UserHandler.RegisterUser)
			users.GET("/validate-code/:code", deps.UserHandler.ValidateCompanyCode)
		}

		// Protected user routes (authenticated users)
		usersProtected := v1.Group("/users")
		usersProtected.Use(customhttp.AuthMiddleware(deps.JWTManager))
		{
			usersProtected.GET("", deps.UserHandler.ListUsers)
			usersProtected.GET("/pending", deps.UserHandler.GetPendingUsers)
			usersProtected.GET("/:id", deps.UserHandler.GetUser)
		}

		// User management routes (Manager or above)
		usersManagement := v1.Group("/users")
		usersManagement.Use(customhttp.AuthMiddleware(deps.JWTManager))
		usersManagement.Use(customhttp.ManagerOrAboveMiddleware())
		{
			usersManagement.POST("/:id/assign-role", deps.UserHandler.AssignRole)
			usersManagement.PUT("/:id", deps.UserHandler.UpdateUser)
			usersManagement.POST("/:id/deactivate", deps.UserHandler.DeactivateUser)
			usersManagement.POST("/:id/activate", deps.UserHandler.ActivateUser)
			usersManagement.DELETE("/:id/reject", deps.UserHandler.RejectUser)
		}

		// ==================== Company Routes (Owner only) ====================
		company := v1.Group("/company")
		company.Use(customhttp.AuthMiddleware(deps.JWTManager))
		company.Use(customhttp.OwnerOnlyMiddleware())
		{
			company.POST("/generate-code", deps.UserHandler.GenerateCompanyCode)
			company.GET("/code", deps.UserHandler.GetCompanyCode)
		}

		// ==================== Sale Points Routes ====================
		salePoints := v1.Group("/sale-points")
		salePoints.Use(customhttp.AuthMiddleware(deps.JWTManager))
		{
			salePoints.GET("", deps.UserHandler.ListSalePoints)
		}

		// Sale points management (Owner only)
		salePointsOwner := v1.Group("/sale-points")
		salePointsOwner.Use(customhttp.AuthMiddleware(deps.JWTManager))
		salePointsOwner.Use(customhttp.OwnerOnlyMiddleware())
		{
			salePointsOwner.POST("", deps.UserHandler.CreateSalePoint)
		}
	}

	return router
}
