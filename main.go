package main

import (
	"log"
	"net/http"

	"go-gin-api-gateway/config"
	"go-gin-api-gateway/controllers"
	"go-gin-api-gateway/middleware"
	"go-gin-api-gateway/utils"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Database connection
	config.InitDB()

	// AutoMigrate User table
	err := config.DB.AutoMigrate(&controllers.User{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Initialize Gin router
	r := gin.Default()

	// Apply global middlewares (e.g., Rate Limiter)
	r.Use(middleware.RateLimiter())

	// Public Endpoints
	r.POST("/register", func(c *gin.Context) {
		var input struct {
			Username string `json:"username" binding:"required"`
			Password string `json:"password" binding:"required"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		user, err := controllers.RegisterUser(input.Username, input.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "User registered successfully",
			"user_id": user.ID,
		})
	})

	r.POST("/login", func(c *gin.Context) {
		var input struct {
			Username string `json:"username" binding:"required"`
			Password string `json:"password" binding:"required"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Verify user credentials
		_, err := controllers.LoginUser(input.Username, input.Password)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}

		// Generate JWT Token
		token, err := utils.GenerateToken(input.Username)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Login successful",
			"token":   token,
		})
	})

	// Protected Endpoints Group
	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware())
	{
		api.GET("/dashboard", func(c *gin.Context) {
			// Retrieve username from context set by AuthMiddleware
			username, _ := c.Get("username")
			
			c.JSON(http.StatusOK, gin.H{
				"message": "Welcome to the protected dashboard",
				"user":    username,
			})
		})
	}

	// Run the server on port 8080
	log.Println("Server is running on port 8080")
	r.Run(":8080")
}
