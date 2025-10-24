package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/githubstu01/NAS-TOOL/pkg/offline/registry"
	"github.com/githubstu01/NAS-TOOL/pkg/offline/provider/halalcloud"
)

// create request body
type createReq struct {
	Provider string `json:"provider" binding:"required"`
	URL      string `json:"url" binding:"required"`
	Filename string `json:"filename"`
}

// POST /api/offline-download
func CreateOfflineDownload(c *gin.Context) {
	var req createReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	provIface, err := registry.NewProvider(req.Provider)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unknown provider"})
		return
	}

	// Support multiple provider implementations by type assertion
	switch prov := provIface.(type) {
	case *halalcloud.HalalCloudProvider:
		// create provider-side task
		taskID, err := prov.CreateTask(context.Background(), req.URL, req.Filename)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// TODO: Persist local task record to DB and save provider_name/provider_task_id
		localID := uuid.New().String()

		c.JSON(http.StatusAccepted, gin.H{
			"local_task_id":    localID,
			"provider_name":    "halalcloud",
			"provider_task_id": taskID,
		})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "provider type not supported"})
	}
}