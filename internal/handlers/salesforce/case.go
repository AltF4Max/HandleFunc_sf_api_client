package salesforce

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	my_api_client "github.com/AltF4Max/sf_api_client"
)

type CaseHandler struct {
	APIClient *my_api_client.APIClient
}

func NewCaseHandler(apiClient *my_api_client.APIClient) *CaseHandler {
	return &CaseHandler{
		APIClient: apiClient,
	}
}

func (h *CaseHandler) GetCaseHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, `{"error": "Only GET method is supported"}`, http.StatusMethodNotAllowed)
		return
	}

	caseID := r.URL.Query().Get("caseId")
	if caseID == "" {
		http.Error(w, `{"error": "caseId parameter is required"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	caseObj, err := h.APIClient.GetCase(ctx, caseID)
	if err != nil {
		errorMessage := fmt.Sprintf(`{"error": "Failed to execute query", "details": "%v"}`, err)
		http.Error(w, errorMessage, http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"subject":  caseObj.Subject,
		"status":   caseObj.Status,
		"priority": caseObj.Priority,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *CaseHandler) CreateCaseHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, `{"error": "Only POST method is supported"}`, http.StatusMethodNotAllowed)
		return
	}
	newCase := &my_api_client.Case{}
	if err := json.NewDecoder(r.Body).Decode(newCase); err != nil {
		sendErrorResponse(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}
	if newCase.Subject == "" {
		sendErrorResponse(w, "Subject is required", http.StatusBadRequest)
		return
	}
	if newCase.Description == "" {
		sendErrorResponse(w, "Description is required", http.StatusBadRequest)
		return
	}

	caseHeaders := my_api_client.CaseHeaders{
		SforceAssignmentRuleHeader: r.Header.Get("Sforce-Assignment-Rule-Header"),
		SforceEmailHeader:          r.Header.Get("Sforce-Email-Header"),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	createdCase, err := h.APIClient.CreateCase(ctx, newCase, caseHeaders)
	if err != nil {
		log.Fatalf("Failed to create case: %v", err)
	}
	log.Printf("✅ Created case with ID: %s", createdCase.ID)

	response := map[string]interface{}{
		"status": "success",
		"caseId": createdCase.ID,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
func (h *CaseHandler) QueryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, `{"error": "Only GET method is supported"}`, http.StatusMethodNotAllowed)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	soql := "SELECT Id, Subject, Status FROM Case LIMIT 5"
	result, err := h.APIClient.Query(ctx, soql)
	if err != nil {
		errorMessage := fmt.Sprintf(`{"error": "Failed to execute query", "details": "%v"}`, err)
		http.Error(w, errorMessage, http.StatusInternalServerError)
		return
	}
	log.Printf("Found %d cases", result.TotalSize)

	response := map[string]interface{}{
		"status":    "success",
		"query":     soql,
		"totalSize": result.TotalSize,
		"done":      result.Done,
		"records":   result.Records,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
func (h *CaseHandler) EmailMessageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, `{"error": "Only POST method is supported"}`, http.StatusMethodNotAllowed)
		return
	}
	params := &my_api_client.EmailMessageParams{}
	if err := json.NewDecoder(r.Body).Decode(params); err != nil {
		sendErrorResponse(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	result, err := h.APIClient.EmailMessage(ctx, *params)
	if err != nil {
		log.Fatalf("Failed to create case: %v", err)
	}
	log.Printf("✅ Created case with ID: %s", result)

	response := map[string]interface{}{
		"status": "success",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *CaseHandler) CreateAttachmentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, `{"error": "Only POST method is supported"}`, http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	err := r.ParseMultipartForm(10 << 20) // 10 MB limit
	if err != nil {
		http.Error(w, `{"error": "Failed to parse form data"}`, http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, `{"error": "File is required"}`, http.StatusBadRequest)
		return
	}
	defer file.Close()

	caseID := r.FormValue("caseId")
	if caseID != "" {
		h.APIClient.SetCaseID(caseID)
	}

	tempDir := os.TempDir()
	tempFile, err := os.CreateTemp(tempDir, "upload-*.tmp")
	if err != nil {
		http.Error(w, `{"error": "Internal server error"}`, http.StatusInternalServerError)
		return
	}
	defer tempFile.Close()
	defer os.Remove(tempFile.Name())

	_, err = io.Copy(tempFile, file)
	if err != nil {
		http.Error(w, `{"error": "Failed to save file"}`, http.StatusInternalServerError)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second) // 60 sec
	defer cancel()

	result, err := h.APIClient.CreateAttachment(ctx, tempFile.Name())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success":  false,
			"error":    err.Error(),
			"filename": header.Filename,
		})
		return
	}
	if success, ok := result["success"].(bool); ok && success {
		var attachmentID string
		if data, ok := result["data"].(map[string]interface{}); ok {
			if id, ok := data["id"].(string); ok {
				attachmentID = id
			}
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"data": map[string]interface{}{
				"id":       attachmentID,
				"filename": header.Filename,
				"caseID":   caseID,
			},
		})

	} else {

		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   "Attachment creation failed",
			"details": result,
		})
	}

}

func sendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	response := my_api_client.ErrorResponse{
		ErrorCode: message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}
