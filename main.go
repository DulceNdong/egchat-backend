package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type Response struct {
	Message string `json:"message"`
	Status  string `json:"status"`
	Version string `json:"version"`
}

type HealthResponse struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
	Database  string `json:"database"`
}

func init() {
	// Cargar variables de entorno
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}
}

func main() {
	// Configurar Gin
	r := gin.Default()

	// Middleware CORS
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Routes
	r.GET("/", func(c *gin.Context) {
		response := Response{
			Message: "EGCHAT API funcionando!",
			Status:  "active",
			Version: "1.0.0",
		}
		c.JSON(http.StatusOK, response)
	})

	r.GET("/health", func(c *gin.Context) {
		health := HealthResponse{
			Status:    "ok",
			Timestamp: fmt.Sprintf("%v", gin.H{"time": gin.Mode()}),
			Database:  "not configured",
		}
		c.JSON(http.StatusOK, health)
	})

	r.GET("/debug", func(c *gin.Context) {
		debug := gin.H{
			"supabase_url": func() string {
				if os.Getenv("SUPABASE_URL") != "" {
					return "✅ set"
				}
				return "❌ missing"
			}(),
			"supabase_key": func() string {
				if os.Getenv("SUPABASE_SERVICE_KEY") != "" {
					return "✅ set"
				}
				return "❌ missing"
			}(),
			"node_env": os.Getenv("NODE_ENV"),
			"port":     os.Getenv("PORT"),
		}
		c.JSON(http.StatusOK, debug)
	})

	// API Routes
	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", handleRegister)
			auth.POST("/login", handleLogin)
		}

		wallet := api.Group("/wallet")
		{
			wallet.GET("/balance", handleGetBalance)
			wallet.POST("/deposit", handleDeposit)
		}

		lia := api.Group("/lia")
		{
			lia.POST("/chat", handleLiaChat)
		}
	}

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 EGCHAT API + Supabase en http://localhost:%s", port)
	log.Printf("   Auth:   POST /api/auth/register | /api/auth/login")
	log.Printf("   Wallet: GET  /api/wallet/balance | POST /api/wallet/deposit")
	log.Printf("   Lia-25: POST /api/lia/chat")

	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// Placeholder handlers - implementar lógica real
func handleRegister(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Register endpoint - TODO: implement"})
}

func handleLogin(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Login endpoint - TODO: implement"})
}

func handleGetBalance(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get balance endpoint - TODO: implement"})
}

func handleDeposit(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Deposit endpoint - TODO: implement"})
}

func handleLiaChat(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "LIA chat endpoint - TODO: implement"})
}
