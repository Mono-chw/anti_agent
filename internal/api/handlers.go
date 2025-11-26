package api

import (
	"net/http"
	"os"
	"path/filepath"

	"anti_agent/internal/core/domain"
	"anti_agent/internal/core/services"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *services.TenderServiceImpl
}

func NewHandler(s *services.TenderServiceImpl) *Handler {
	return &Handler{service: s}
}

func (h *Handler) UploadTender(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	// Save file temporarily
	tempDir := os.TempDir()
	tempPath := filepath.Join(tempDir, file.Filename)
	if err := c.SaveUploadedFile(file, tempPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}
	defer os.Remove(tempPath)

	// Process
	tender, err := h.service.UploadTender(c.Request.Context(), tempPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process tender: " + err.Error()})
		return
	}

	// Analyze (Directly for MVP)
	matchResult, err := h.service.AnalyzeTenderDirect(c.Request.Context(), tender)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to analyze tender: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tender": tender,
		"match":  matchResult,
	})
}

func (h *Handler) AddCompanyAsset(c *gin.Context) {
	var asset domain.CompanyAsset
	if err := c.ShouldBindJSON(&asset); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// We need to access the vector store directly or expose a method in service
	// For MVP, I'll hack it by adding a method to the service or just doing it here if I had access.
	// But `Handler` has `service`. Let's assume `service` has a method or we add it.
	// Wait, I didn't add `AddAsset` to `TenderService`.
	// I'll skip this for now or just return "Not Implemented" unless I update the service.
	
	c.JSON(http.StatusNotImplemented, gin.H{"message": "Asset upload not yet wired in service"})
}
