
package controllers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Send JSON error responses.
func uploadError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

func UploadFile(w http.ResponseWriter, r *http.Request) {

	// Only POST requests are allowed.
	if r.Method != http.MethodPost {
		uploadError(w, http.StatusMethodNotAllowed, "Only POST requests are allowed")
		return
	}

	// Limit the complete request size to 100 MB.
	r.Body = http.MaxBytesReader(w, r.Body, 100<<20)

	// Parse the multipart form.
	err := r.ParseMultipartForm(100 << 20)

	if err != nil {
		var maxBytesError *http.MaxBytesError

		if errors.As(err, &maxBytesError) {
			uploadError(w, http.StatusRequestEntityTooLarge, "File size exceeds the 100 MB upload limit")
			return
		}

		uploadError(w, http.StatusBadRequest, "Invalid multipart form data")
		return
	}

	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	// Get the uploaded file.
	file, header, err := r.FormFile("file")

	if err != nil {
		uploadError(w, http.StatusBadRequest, "No file selected. Please select a file")
		return
	}
	defer file.Close()

	// Check whether the file is empty.
	if header.Size == 0 {
		uploadError(w, http.StatusBadRequest, "The selected file is empty")
		return
	}

	// Check the file extension.
	extension := strings.ToLower(filepath.Ext(header.Filename))

	allowedTypes := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".webp": true,
		".pdf":  true,
		".docx": true,
		".txt":  true,
	}

	if !allowedTypes[extension] {
		uploadError(w, http.StatusBadRequest, "Unsupported file type. Allowed: JPG, JPEG, PNG, WEBP, PDF, DOCX and TXT")
		return
	}

	// Read the first 512 bytes to detect the actual file type.
	buffer := make([]byte, 512)

	n, err := file.Read(buffer)

	if err != nil && err != io.EOF {
		uploadError(w, http.StatusInternalServerError, "Unable to read the uploaded file")
		return
	}

	// Detect the actual content type.
	contentType := http.DetectContentType(buffer[:n])

	validContent := false

	switch extension {
	case ".jpg", ".jpeg":
		validContent = strings.HasPrefix(contentType, "image/jpeg")

	case ".png":
		validContent = strings.HasPrefix(contentType, "image/png")

	case ".webp":
		validContent = strings.HasPrefix(contentType, "image/webp")

	case ".pdf":
		validContent = strings.HasPrefix(contentType, "application/pdf")

	case ".txt":
		validContent = strings.HasPrefix(contentType, "text/plain")

	case ".docx":
		validContent = contentType == "application/zip"
	}

	if !validContent {
		uploadError(w, http.StatusBadRequest, "File content does not match its extension")
		return
	}

	// Create the uploads folder if it doesn't exist.
	if err := os.MkdirAll("uploads", 0755); err != nil {
		uploadError(w, http.StatusInternalServerError, "Unable to create the uploads folder")
		return
	}

	// Generate a unique filename.
	uniqueName := bson.NewObjectID().Hex() + extension
	filePath := filepath.Join("uploads", uniqueName)

	// Create the destination file.
	dst, err := os.Create(filePath)

	if err != nil {
		uploadError(w, http.StatusInternalServerError, "Unable to create the destination file")
		return
	}

	// Close the file and remove incomplete uploads if saving fails.
	saveSuccessful := false

	defer func() {
		dst.Close()

		if !saveSuccessful {
			os.Remove(filePath)
		}
	}()

	// Save the first 512 bytes.
	if _, err := dst.Write(buffer[:n]); err != nil {
		uploadError(w, http.StatusInternalServerError, "Failed to write file data")
		return
	}

	// Save the remaining file data.
	if _, err := io.Copy(dst, file); err != nil {
		uploadError(w, http.StatusInternalServerError, "Failed to save the complete file")
		return
	}

	saveSuccessful = true

	// Return successful upload response.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":  "File uploaded successfully",
		"fileName": filepath.Base(header.Filename),
		"storedFileName": uniqueName,
		"filePath": filePath,
		"size":     header.Size,
	})
}
