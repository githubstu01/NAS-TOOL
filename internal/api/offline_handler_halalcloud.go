package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/githubstu01/NAS-TOOL/pkg/offline/registry"
)

// CreateOfflineDownloadRequest represents the request to create an offline download task.
type CreateOfflineDownloadRequest struct {
	URL      string `json:"url"`
	Filename string `json:"filename"`
	Provider string `json:"provider"` // provider name, e.g., "halalcloud"
}

// CreateOfflineDownloadResponse represents the response after creating an offline download task.
type CreateOfflineDownloadResponse struct {
	LocalTaskID    string `json:"local_task_id"`
	ProviderName   string `json:"provider_name"`
	ProviderTaskID string `json:"provider_task_id"`
	Status         string `json:"status"`
	Message        string `json:"message,omitempty"`
}

// ErrorResponse represents an error response.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// HalalCloudOfflineHandler handles offline download creation for HalalCloud provider.
// This is a simple handler example that creates tasks and returns the IDs.
// TODO: Integrate with the actual HTTP framework/router used by NAS-TOOL.
// TODO: Implement database persistence for task records.
func HalalCloudOfflineHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed", "Only POST method is supported")
		return
	}

	var req CreateOfflineDownloadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	// Validate request
	if req.URL == "" {
		writeError(w, http.StatusBadRequest, "Missing URL", "URL is required")
		return
	}
	if req.Filename == "" {
		writeError(w, http.StatusBadRequest, "Missing filename", "Filename is required")
		return
	}

	// Default to halalcloud if provider not specified
	providerName := req.Provider
	if providerName == "" {
		providerName = "halalcloud"
	}

	// Get provider from registry
	provider, err := registry.Get(providerName)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid provider", err.Error())
		return
	}

	// Create a local task ID (UUID)
	localTaskID := uuid.New().String()

	// Create task with the provider
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	providerTaskID, err := provider.CreateTask(ctx, req.URL, req.Filename)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create task", err.Error())
		return
	}

	// TODO: Persist task record to database with the following fields:
	// - local_task_id (localTaskID)
	// - provider_name (providerName)
	// - provider_task_id (providerTaskID)
	// - url (req.URL)
	// - filename (req.Filename)
	// - status ("pending" or from provider)
	// - created_at (time.Now())
	// - updated_at (time.Now())
	//
	// Example pseudo-code:
	// err = db.CreateOfflineTask(&OfflineTask{
	//     LocalTaskID:    localTaskID,
	//     ProviderName:   providerName,
	//     ProviderTaskID: providerTaskID,
	//     URL:            req.URL,
	//     Filename:       req.Filename,
	//     Status:         "pending",
	//     CreatedAt:      time.Now(),
	//     UpdatedAt:      time.Now(),
	// })
	// if err != nil {
	//     writeError(w, http.StatusInternalServerError, "Failed to save task", err.Error())
	//     return
	// }

	// Return response
	resp := CreateOfflineDownloadResponse{
		LocalTaskID:    localTaskID,
		ProviderName:   providerName,
		ProviderTaskID: providerTaskID,
		Status:         "pending",
		Message:        "Task created successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

// GetOfflineTaskHandler retrieves the status of an offline download task.
// TODO: Implement this handler to query task status from provider and/or database.
func GetOfflineTaskHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: Extract local_task_id from URL path or query parameters
	// TODO: Query database for task record
	// TODO: If provider_task_id exists, query provider for latest status
	// TODO: Update database with latest status
	// TODO: Return task information
	writeError(w, http.StatusNotImplemented, "Not implemented", "Task status query not yet implemented")
}

// writeError writes an error response in JSON format.
func writeError(w http.ResponseWriter, statusCode int, errorMsg, details string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{
		Error:   errorMsg,
		Message: details,
	})
}

// RegisterHandlers registers all offline download handlers.
// TODO: Call this function during application initialization to register routes.
// Example (using a hypothetical router):
//
//	func RegisterHandlers(router *Router) {
//	    router.HandleFunc("/api/offline/halalcloud/create", HalalCloudOfflineHandler)
//	    router.HandleFunc("/api/offline/task/{id}", GetOfflineTaskHandler)
//	}
func RegisterHandlers(mux *http.ServeMux) {
	mux.HandleFunc("/api/offline/halalcloud/create", HalalCloudOfflineHandler)
	mux.HandleFunc("/api/offline/task/", GetOfflineTaskHandler)
}

// Example usage:
//
//	func main() {
//	    mux := http.NewServeMux()
//	    api.RegisterHandlers(mux)
//	    http.ListenAndServe(":8080", mux)
//	}
