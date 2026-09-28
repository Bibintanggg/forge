package handler

import (
	"net/http"

	"github.com/Bibintanggg/forge/internal/api/service"
	"github.com/gin-gonic/gin"
)

type ToolsHandler struct {
	service service.ToolsService
}

func NewToolsHandler(service service.ToolsService) *ToolsHandler {
	return &ToolsHandler{
		service: service,
	}
}

type FormatJSONRequest struct {
	Input string `json:"input" binding:"required"`
}

type ValidateJSONRequest struct {
	Input string `json:"input" binding:"required"`
}

func (h *ToolsHandler) FormatJSON(c *gin.Context) {
	var req FormatJSONRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Request",
		})
		return
	}

	result, err := h.service.FormatJSON(req.Input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid JSON",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result": result,
	})
}

func (h *ToolsHandler) ValidateJSON(c *gin.Context) {
	var req ValidateJSONRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request",
		})
		return
	}

	validate := h.service.ValidateJSON(req.Input)

	c.JSON(http.StatusOK, gin.H{
		"valid": validate,
	})
}
