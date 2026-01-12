package routes

import (
	"burung-api/internal/handlers"
	"burung-api/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRoutes(r *gin.Engine) {
	// Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.Group("/api")

	// Auth routes (public)
	authHandler := handlers.NewAuthHandler()
	auth := api.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/logout", middleware.AuthMiddleware(), authHandler.Logout)
	}

	// Profile routes (protected)
	profileHandler := handlers.NewProfileHandler()
	profile := api.Group("/profile")
	profile.Use(middleware.AuthMiddleware())
	{
		profile.GET("", profileHandler.GetProfile)
		profile.PUT("", profileHandler.UpdateProfile)
		profile.PUT("/balance", profileHandler.UpdateBalance)
	}

	// Merchant routes (public)
	merchantHandler := handlers.NewMerchantHandler()
	merchants := api.Group("/merchants")
	{
		merchants.GET("", merchantHandler.GetMerchants)
		merchants.GET("/:id", merchantHandler.GetMerchant)
	}

	// Cup routes (public)
	cupHandler := handlers.NewCupHandler()
	cups := api.Group("/cups")
	{
		cups.GET("", cupHandler.GetCups)
		cups.GET("/:id", cupHandler.GetCup)
	}

	// Transaction routes (protected)
	transactionHandler := handlers.NewTransactionHandler()
	transactions := api.Group("/transactions")
	transactions.Use(middleware.AuthMiddleware())
	{
		transactions.GET("", transactionHandler.GetTransactions)
		transactions.GET("/active", transactionHandler.GetActiveRentals)
		transactions.POST("/borrow", transactionHandler.Borrow)
		transactions.POST("/return/:id", transactionHandler.Return)
	}

	// Challenge routes (mixed)
	challengeHandler := handlers.NewChallengeHandler()
	challenges := api.Group("/challenges")
	{
		challenges.GET("", challengeHandler.GetChallenges)
		challenges.GET("/:id", challengeHandler.GetChallenge)
	}

	// User challenges (protected)
	userChallenges := api.Group("/user-challenges")
	userChallenges.Use(middleware.AuthMiddleware())
	{
		userChallenges.GET("", challengeHandler.GetUserChallenges)
		userChallenges.POST("/:challengeId/join", challengeHandler.JoinChallenge)
		userChallenges.PUT("/:id", challengeHandler.UpdateProgress)
	}
}
