	package api

	import (
		"net/http"

		"github.com/Bibintanggg/forge/internal/api/handler"
		"github.com/Bibintanggg/forge/internal/api/service"
		"github.com/gin-gonic/gin"
	)

	func NewRouter() *gin.Engine {
		router := gin.Default()

		doctorService := service.NewDoctorService()
		doctorHandler := handler.NewDoctorHandler(*doctorService)

		toolsService := service.NewToolsService()
		toolsHandler := handler.NewToolsHandler(*toolsService)

		router.GET("/api/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":  "ok",
				"service": "forge-api",
			})
		})

		router.GET("/api/doctor", doctorHandler.GetDoctor)
		router.POST("/api/tools/json/format", toolsHandler.FormatJSON)
		router.POST("/api/tools/json/validate", toolsHandler.ValidateJSON)

		return router
	}
