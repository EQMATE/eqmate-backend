package handler

import (
    "net/http"
    "path"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"

    "github.com/EQMATE/eqmate-backend/internal/storage"
)

type FileHandler struct {
    storage *storage.MinIOStorage
}

func NewFileHandler(storage *storage.MinIOStorage) *FileHandler {
    return &FileHandler{
        storage: storage,
    }
}

func (h *FileHandler) Upload(c *gin.Context) {
    const maxFileSize = 5 * 1024 * 1024 // 5 MB

    // 1. Get file from multipart form
    fileHeader, err := c.FormFile("file")
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "file is required",
        })
        return
    }

    // 2. Validate file size
    if fileHeader.Size <= 0 || fileHeader.Size > maxFileSize {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "file size must be between 1 byte and 5 MB",
        })
        return
    }

    // 3. Open uploaded file
    file, err := fileHeader.Open()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "failed to read uploaded file",
        })
        return
    }
    defer file.Close()

    // 4. Detect actual content type
    buffer := make([]byte, 512)
    n, err := file.Read(buffer)
    if err != nil && n == 0 {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "cannot read uploaded file",
        })
        return
    }

    contentType := http.DetectContentType(buffer[:n])

    allowedTypes := map[string]string{
        "image/jpeg": ".jpg",
        "image/png":  ".png",
    }

    extension, allowed := allowedTypes[contentType]
    if !allowed {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "only JPEG and PNG images are allowed",
        })
        return
    }

    // 5. Generate a unique object key
    objectKey := path.Join("uploads", uuid.NewString()+extension)

    // 6. Reset file position before uploading
    if _, err := file.Seek(0, 0); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "failed to process uploaded file",
        })
        return
    }

    // 7. Upload to MinIO
    _, err = h.storage.Upload(
        c.Request.Context(),
        objectKey,
        file,
        fileHeader.Size,
        contentType,
    )
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "failed to upload file",
        })
        return
    }

    // 8. Return upload result
    c.JSON(http.StatusCreated, gin.H{
        "message":      "file uploaded successfully",
        "object_key":   objectKey,
        "content_type": contentType,
        "size":         fileHeader.Size,
    })
}