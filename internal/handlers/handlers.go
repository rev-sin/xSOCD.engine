package handlers

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"xSOCD.engine/internal/database"
	"xSOCD.engine/internal/models"
	"xSOCD.engine/internal/utils"
)

func GetConfig(c *gin.Context) {
	var activeSets []uint
	database.DB.Model(&models.Set{}).Where("active = ?", true).Pluck("id", &activeSets)

	var windowConf models.GlobalConfig
	database.DB.First(&windowConf, "key = ?", "window_end")

	var namingConf models.GlobalConfig
	database.DB.First(&namingConf, "key = ?", "naming_pattern")

	c.JSON(http.StatusOK, gin.H{
		"active_sets":        activeSets,
		"allowed_extensions": []string{"java", "py", "c", "cpp", "js", "pdf"},
		"naming_pattern":     namingConf.Value,
		"submission_window": gin.H{
			"end":     windowConf.Value,
			"is_open": true,
		},
		"server_time": time.Now().UTC().Format(time.RFC3339),
	})
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func SubmitAssignment(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	roll := c.PostForm("roll")
	name := c.PostForm("name")
	setStr := c.PostForm("set")

	if roll == "" || name == "" || setStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing roll, name, or set"})
		return
	}

	var setID uint
	fmt.Sscanf(setStr, "%d", &setID)

	var set models.Set
	if result := database.DB.First(&set, setID); result.Error != nil || !set.Active {
		c.JSON(http.StatusForbidden, gin.H{"error": "Set is inactive or invalid"})
		return
	}

	serverTime := time.Now().UTC()

	var windowConf models.GlobalConfig
	database.DB.First(&windowConf, "key = ?", "window_end")
	windowEnd, _ := time.Parse(time.RFC3339, windowConf.Value)

	status := "intime"
	if serverTime.After(windowEnd) {
		status = "late"
	}

	targetDir := utils.GetStoragePath(setID, status, roll)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Storage failure"})
		return
	}

	finalFilename := fmt.Sprintf("%s_SET%d.zip", roll, setID)
	finalPath := filepath.Join(targetDir, finalFilename)

	if err := c.SaveUploadedFile(file, finalPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	submission := models.Submission{
		Roll:      roll,
		SetID:     setID,
		Status:    status,
		Filename:  finalFilename,
		FilePath:  finalPath,
		CreatedAt: serverTime,
	}
	database.DB.Create(&submission)

	log.Printf("📥 [%s] Submission: %s | Set: %d | Status: %s", serverTime.Format(time.RFC3339), roll, setID, status)

	c.JSON(http.StatusCreated, gin.H{
		"message":       "Submission accepted",
		"submission_id": submission.ID,
		"status":        status,
		"timestamp":     serverTime.Format(time.RFC3339),
	})
}

func GetVersion(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"latest_version": "1.0.0",
		"download_url":   "http://localhost:8080/downloads/cli",
	})
}

func ToggleSet(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid body"})
		return
	}

	isActive := req.Status == "active"
	database.DB.Model(&models.Set{}).Where("id = ?", id).Update("active", isActive)

	c.JSON(http.StatusOK, gin.H{"message": "Set updated", "id": id, "active": isActive})
}

func GetSubmissions(c *gin.Context) {
	var subs []models.Submission
	query := database.DB.Model(&models.Submission{})
	if set := c.Query("set"); set != "" {
		query = query.Where("set_id = ?", set)
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	query.Find(&subs)
	c.JSON(http.StatusOK, gin.H{"count": len(subs), "data": subs})
}

func GetAllSets(c *gin.Context) {
	var sets []models.Set
	database.DB.Find(&sets)
	c.JSON(http.StatusOK, gin.H{"sets": sets})
}
