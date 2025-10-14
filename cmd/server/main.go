package main

import (
	"log"
	"media-processor/internal/database"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Advertencia: No se encontro archivo .env, usando variables del sistema")
	}

	if err := database.Connect(); err != nil {
		log.Fatalf("Error fatal al conectar a la base de datos: %v", err)
	}
	defer database.Close()

	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.DebugMode)
	}

	router := gin.Default()

	// configurar cors permisvo para desarrollo local
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:*", "http://127.0.0.1:*", "http://host.docker.internal:*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		AllowWildcard:    true,
		MaxAge:           12 * time.Hour,
	}))

	// definir el grupo de rutas para la API
	api := router.Group("/api")
	{
		api.GET("/health", healthCheck)
		api.GET("/health/db", dbHealthCheck)
	}

	// obtener puerto desde la variable de entorno o usar 8080 por defecto
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// iniciar el servidor
	log.Printf("Servidor iniciado en http://localhost:%s/", port)
	log.Printf("Health check en http://localhost:%s/api/health", port)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "OK - HOT RELOAD TEST", // ← CAMBIAR ESTA LÍNEA
		"timestamp": time.Now().Unix(),
		"service":   "media-processor",
		"version":   "1.1.0",
	})
}

func dbHealthCheck(c *gin.Context) {
	if err := database.DB.Ping(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "error",
			"error":  "Database connection failed",
		})
		return

	}
	c.JSON(http.StatusOK, gin.H{
		"status":   "OK",
		"database": "connected",
	})
}
