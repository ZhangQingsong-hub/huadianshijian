package routes

import (
	"huadianshijian/controllers"
	"huadianshijian/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Serve static files
	r.Static("/static", "./static")
	r.Static("/uploads", "./uploads")

	api := r.Group("/api/v1")

	// Public routes
	public := api.Group("/public")
	{
		public.POST("/register", controllers.Register)
		public.GET("/captcha", controllers.GetCaptcha)
		public.POST("/login", controllers.Login)
		public.GET("/check-admin", controllers.CheckAdmin)
		public.GET("/flowers", controllers.GetFlowers)
		public.GET("/flowers/recommended", controllers.GetRecommendedFlowers)
		public.GET("/flowers/:id", controllers.GetFlowerDetail)
		public.GET("/categories", controllers.GetCategories)
	}

	// User routes (JWT required, role=user)
	user := api.Group("/user")
	user.Use(middleware.AuthRequired())
	{
		user.GET("/profile", controllers.GetProfile)
		user.PUT("/profile", controllers.UpdateProfile)
		user.GET("/addresses", controllers.GetAddresses)
		user.POST("/addresses", controllers.CreateAddress)
		user.PUT("/addresses/:id", controllers.UpdateAddress)
		user.DELETE("/addresses/:id", controllers.DeleteAddress)
		user.PUT("/addresses/:id/default", controllers.SetDefaultAddress)
		user.GET("/cart", controllers.GetCart)
		user.POST("/cart", controllers.AddToCart)
		user.PUT("/cart/:id", controllers.UpdateCartItem)
		user.DELETE("/cart/:id", controllers.DeleteCartItem)
		user.DELETE("/cart", controllers.ClearCart)
		user.POST("/orders", controllers.CreateOrder)
		user.GET("/orders", controllers.GetOrders)
		user.GET("/orders/:id", controllers.GetOrderDetail)
		user.PUT("/orders/:id/cancel", controllers.CancelOrder)
		user.PUT("/orders/:id/confirm", controllers.ConfirmReceived)
		user.PUT("/orders/:id/pay", controllers.PayOrder)
		user.POST("/orders/:id/review", controllers.CreateReview)
		user.GET("/reviews", controllers.GetMyReviews)
	}

	// Admin routes (JWT required, role=admin)
	admin := api.Group("/admin")
	admin.Use(middleware.AuthRequired(), middleware.AdminRequired())
	{
		admin.GET("/dashboard", controllers.GetDashboard)
		admin.GET("/dashboard/charts", controllers.GetDashboardCharts)
		admin.GET("/flowers", controllers.AdminGetFlowers)
		admin.POST("/flowers", controllers.AdminCreateFlower)
		admin.PUT("/flowers/:id", controllers.AdminUpdateFlower)
		admin.DELETE("/flowers/:id", controllers.AdminDeleteFlower)
		admin.PUT("/flowers/:id/status", controllers.AdminToggleFlowerStatus)
		admin.GET("/categories", controllers.AdminGetCategories)
		admin.POST("/categories", controllers.AdminCreateCategory)
		admin.PUT("/categories/:id", controllers.AdminUpdateCategory)
		admin.DELETE("/categories/:id", controllers.AdminDeleteCategory)
		admin.GET("/orders", controllers.AdminGetOrders)
		admin.PUT("/orders/:id/ship", controllers.AdminShipOrder)
		admin.PUT("/orders/:id/cancel", controllers.AdminCancelOrder)
		admin.GET("/users", controllers.AdminGetUsers)
		admin.PUT("/users/:id", controllers.AdminUpdateUser)
		admin.GET("/reviews", controllers.AdminGetReviews)
		admin.DELETE("/reviews/:id", controllers.AdminDeleteReview)
		admin.POST("/upload", controllers.UploadImage)
	}
}
