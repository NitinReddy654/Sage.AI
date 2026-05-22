package handlers

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sage-ai-v2/pkg/logger"
	"strings"
	"time"
)

// UploadFileHandler is the entry point for handling file uploads
func UploadFileHandler(w http.ResponseWriter, r *http.Request) {
	HandleFileUpload(w, r)
}

// UploadResponse defines the response for file uploads
type UploadResponse struct {
	Success  bool     `json:"success"`
	FilePath string   `json:"filePath"`
	Headers  []string `json:"headers,omitempty"`
	Error    string   `json:"error,omitempty"`
}

// HandleFileUpload processes file uploads, particularly CSVs
func HandleFileUpload(w http.ResponseWriter, r *http.Request) {
	// Handle preflight CORS request
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	// Set headers for actual response
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	// Check request method
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse multipart form (max 50MB)
	err := r.ParseMultipartForm(50 << 20)
	if err != nil {
		logger.ErrorLogger.Printf("Error parsing multipart form: %v", err)
		sendUploadError(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	// Get file from form
	file, handler, err := r.FormFile("file")
	if err != nil {
		logger.ErrorLogger.Printf("Error retrieving file: %v", err)
		sendUploadError(w, "Error retrieving file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Check file extension
	ext := strings.ToLower(filepath.Ext(handler.Filename))
	if ext != ".csv" {
		sendUploadError(w, "Only CSV files are supported", http.StatusBadRequest)
		return
	}

	logger.InfoLogger.Printf("Received file: %s, size: %d bytes", handler.Filename, handler.Size)

	// Create uploads directory if it doesn't exist
	uploadsDir := filepath.Join("data", "uploads")
	if err := os.MkdirAll(uploadsDir, 0755); err != nil {
		logger.ErrorLogger.Printf("Error creating uploads directory: %v", err)
		sendUploadError(w, "Server error", http.StatusInternalServerError)
		return
	}

	// Create a unique filename
	filename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), handler.Filename)
	filePath := filepath.Join(uploadsDir, filename)

	// Create the file
	dst, err := os.Create(filePath)
	if err != nil {
		logger.ErrorLogger.Printf("Error creating file: %v", err)
		sendUploadError(w, "Error saving file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// Copy the uploaded file to the created file
	if _, err := io.Copy(dst, file); err != nil {
		logger.ErrorLogger.Printf("Error copying file content: %v", err)
		sendUploadError(w, "Error saving file", http.StatusInternalServerError)
		return
	}

	logger.InfoLogger.Printf("File saved to: %s", filePath)

	// Extract CSV headers
	headers, err := extractCSVHeaders(filePath)
	if err != nil {
		logger.ErrorLogger.Printf("Error extracting CSV headers: %v", err)
		// Continue despite header extraction failure
	}

	// Prepare response
	response := UploadResponse{
		Success:  true,
		FilePath: filename, // Return just the filename, not the full path
		Headers:  headers,
	}

	// Return JSON response
	if err := json.NewEncoder(w).Encode(response); err != nil {
		logger.ErrorLogger.Printf("Error encoding response: %v", err)
		sendUploadError(w, "Error encoding response", http.StatusInternalServerError)
		return
	}
}

// extractCSVHeaders reads the first line of a CSV file to get column headers
func extractCSVHeaders(filePath string) ([]string, error) {
	// Open the file
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("error opening CSV file: %w", err)
	}
	defer file.Close()

	// Create a new CSV reader
	reader := csv.NewReader(file)

	// Read the first line which contains headers
	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("error reading CSV headers: %w", err)
	}

	// Remove BOM if present in the first header
	if len(headers) > 0 && strings.HasPrefix(headers[0], "\ufeff") {
		headers[0] = strings.TrimPrefix(headers[0], "\ufeff")
	}

	// Trim whitespace from headers
	for i, header := range headers {
		headers[i] = strings.TrimSpace(header)
	}

	return headers, nil
}

// sendUploadError sends a JSON-formatted error response
func sendUploadError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := UploadResponse{
		Success: false,
		Error:   message,
	}

	json.NewEncoder(w).Encode(response)
}
