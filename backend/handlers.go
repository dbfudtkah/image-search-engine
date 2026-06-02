package main

import (
	"database/sql"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	_ "image/gif"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func UploadImageHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Parse multipart form
		if err := c.Request.ParseMultipartForm(32 << 20); err != nil { // 32MB max
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Failed to parse form"})
			return
		}

		file, handler, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "No file provided"})
			return
		}
		defer file.Close()

		// Generate unique filename
		imageID := uuid.New().String()
		extension := getFileExtension(handler.Filename)
		filename := imageID + extension

		// Read file to get dimensions
		fileData, err := io.ReadAll(file)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to read file"})
			return
		}

		// Get image dimensions
		config, _, err := image.DecodeConfig(strings.NewReader(string(fileData)))
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid image file"})
			return
		}

		// Save file (in production, use S3 or similar)
		filePath := "uploads/" + filename
		// For now, we'll just store metadata

		// Insert into database
		mimeType := handler.Header.Get("Content-Type")
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}

		query := `
			INSERT INTO images (id, filename, original_filename, file_path, file_size, width, height, mime_type, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id, filename, original_filename, file_path, file_size, width, height, mime_type, created_at, updated_at
		`

		var img Image
		if err := db.QueryRow(
			query,
			imageID,
			filename,
			handler.Filename,
			filePath,
			handler.Size,
			config.Width,
			config.Height,
			mimeType,
			time.Now(),
			time.Now(),
		).Scan(
			&img.ID, &img.Filename, &img.OriginalFilename, &img.FilePath,
			&img.FileSize, &img.Width, &img.Height, &img.MimeType,
			&img.CreatedAt, &img.UpdatedAt,
		); err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to save image"})
			return
		}

		c.JSON(http.StatusCreated, img)
	}
}

func GetImagesHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		page := 1
		pageSize := 20

		if p := c.Query("page"); p != "" {
			pageNum, err := strconv.Atoi(p)
			if err == nil && pageNum > 0 {
				page = pageNum
			}
		}

		if ps := c.Query("pageSize"); ps != "" {
			pageNumSize, err := strconv.Atoi(ps)
			if err == nil && pageNumSize > 0 && pageNumSize <= 100 {
				pageSize = pageNumSize
			}
		}

		offset := (page - 1) * pageSize

		var total int64
		err := db.QueryRow("SELECT COUNT(*) FROM images").Scan(&total)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to count images"})
			return
		}

		rows, err := db.Query(`
			SELECT id, filename, original_filename, file_path, file_size, width, height, mime_type, created_at, updated_at
			FROM images
			ORDER BY created_at DESC
			LIMIT $1 OFFSET $2
		`, pageSize, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to fetch images"})
			return
		}
		defer rows.Close()

		var images []Image
		for rows.Next() {
			var img Image
			if err := rows.Scan(
				&img.ID, &img.Filename, &img.OriginalFilename, &img.FilePath,
				&img.FileSize, &img.Width, &img.Height, &img.MimeType,
				&img.CreatedAt, &img.UpdatedAt,
			); err != nil {
				c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to scan image"})
				return
			}
			images = append(images, img)
		}

		totalPages := (total + int64(pageSize) - 1) / int64(pageSize)
		c.JSON(http.StatusOK, PaginatedResponse{
			Data:       images,
			Total:      total,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
		})
	}
}

func GetImageHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var img Image
		err := db.QueryRow(`
			SELECT id, filename, original_filename, file_path, file_size, width, height, mime_type, created_at, updated_at, exif_data
			FROM images
			WHERE id = $1
		`, id).Scan(
			&img.ID, &img.Filename, &img.OriginalFilename, &img.FilePath,
			&img.FileSize, &img.Width, &img.Height, &img.MimeType,
			&img.CreatedAt, &img.UpdatedAt, &img.ExifData,
		)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "Image not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to fetch image"})
			return
		}

		c.JSON(http.StatusOK, img)
	}
}

func DeleteImageHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		result, err := db.Exec("DELETE FROM images WHERE id = $1", id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to delete image"})
			return
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil || rowsAffected == 0 {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "Image not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Image deleted successfully"})
	}
}

func UpdateImageTagsHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var req struct {
			Tags []string `json:"tags"`
		}

		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid request"})
			return
		}

		// Delete existing tags
		if _, err := db.Exec("DELETE FROM image_tags WHERE image_id = $1", id); err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to update tags"})
			return
		}

		// Add new tags
		for _, tagName := range req.Tags {
			tagID := uuid.New().String()

			_, err := db.Exec(`
				INSERT INTO tags (id, name) VALUES ($1, $2)
				ON CONFLICT (name) DO NOTHING
			`, tagID, tagName)
			if err != nil {
				continue
			}

			var existingTagID string
			db.QueryRow("SELECT id FROM tags WHERE name = $1", tagName).Scan(&existingTagID)

			_, err = db.Exec(`
				INSERT INTO image_tags (image_id, tag_id) VALUES ($1, $2)
				ON CONFLICT DO NOTHING
			`, id, existingTagID)
		}

		c.JSON(http.StatusOK, gin.H{"message": "Tags updated successfully"})
	}
}

func SearchImagesHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		q := c.Query("q")
		page := 1
		pageSize := 20

		if p := c.Query("page"); p != "" {
			pageNum, _ := strconv.Atoi(p)
			if pageNum > 0 {
				page = pageNum
			}
		}

		offset := (page - 1) * pageSize

		query := `
			SELECT id, filename, original_filename, file_path, file_size, width, height, mime_type, created_at, updated_at
			FROM images
			WHERE original_filename ILIKE $1 OR CAST(exif_data AS TEXT) ILIKE $1
			ORDER BY created_at DESC
			LIMIT $2 OFFSET $3
		`

		searchTerm := "%" + q + "%"
		rows, err := db.Query(query, searchTerm, pageSize, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Search failed"})
			return
		}
		defer rows.Close()

		var images []Image
		for rows.Next() {
			var img Image
			if err := rows.Scan(
				&img.ID, &img.Filename, &img.OriginalFilename, &img.FilePath,
				&img.FileSize, &img.Width, &img.Height, &img.MimeType,
				&img.CreatedAt, &img.UpdatedAt,
			); err != nil {
				continue
			}
			images = append(images, img)
		}

		c.JSON(http.StatusOK, gin.H{
			"data":     images,
			"page":     page,
			"pageSize": pageSize,
			"query":    q,
		})
	}
}

func AdvancedSearchHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var search SearchQuery
		if err := c.BindQuery(&search); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid query parameters"})
			return
		}

		if search.Page == 0 {
			search.Page = 1
		}
		if search.PageSize == 0 {
			search.PageSize = 20
		}

		query := "SELECT id, filename, original_filename, file_path, file_size, width, height, mime_type, created_at, updated_at FROM images WHERE 1=1"
		var args []interface{}
		argIndex := 1

		if search.Keyword != "" {
			query += fmt.Sprintf(" AND original_filename ILIKE $%d", argIndex)
			args = append(args, "%"+search.Keyword+"%")
			argIndex++
		}

		if !search.StartDate.IsZero() {
			query += fmt.Sprintf(" AND created_at >= $%d", argIndex)
			args = append(args, search.StartDate)
			argIndex++
		}

		if !search.EndDate.IsZero() {
			query += fmt.Sprintf(" AND created_at <= $%d", argIndex)
			args = append(args, search.EndDate)
			argIndex++
		}

		if search.MinWidth > 0 {
			query += fmt.Sprintf(" AND width >= $%d", argIndex)
			args = append(args, search.MinWidth)
			argIndex++
		}

		if search.MaxWidth > 0 {
			query += fmt.Sprintf(" AND width <= $%d", argIndex)
			args = append(args, search.MaxWidth)
			argIndex++
		}

		if search.MinHeight > 0 {
			query += fmt.Sprintf(" AND height >= $%d", argIndex)
			args = append(args, search.MinHeight)
			argIndex++
		}

		if search.MaxHeight > 0 {
			query += fmt.Sprintf(" AND height <= $%d", argIndex)
			args = append(args, search.MaxHeight)
			argIndex++
		}

		if search.MinSize > 0 {
			query += fmt.Sprintf(" AND file_size >= $%d", argIndex)
			args = append(args, search.MinSize)
			argIndex++
		}

		if search.MaxSize > 0 {
			query += fmt.Sprintf(" AND file_size <= $%d", argIndex)
			args = append(args, search.MaxSize)
			argIndex++
		}

		if search.MimeType != "" {
			query += fmt.Sprintf(" AND mime_type ILIKE $%d", argIndex)
			args = append(args, "%"+search.MimeType+"%")
			argIndex++
		}

		query += " ORDER BY created_at DESC"

		offset := (search.Page - 1) * search.PageSize
		query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
		args = append(args, search.PageSize, offset)

		rows, err := db.Query(query, args...)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Search failed"})
			return
		}
		defer rows.Close()

		var images []Image
		for rows.Next() {
			var img Image
			if err := rows.Scan(
				&img.ID, &img.Filename, &img.OriginalFilename, &img.FilePath,
				&img.FileSize, &img.Width, &img.Height, &img.MimeType,
				&img.CreatedAt, &img.UpdatedAt,
			); err != nil {
				continue
			}
			images = append(images, img)
		}

		c.JSON(http.StatusOK, gin.H{
			"data":     images,
			"page":     search.Page,
			"pageSize": search.PageSize,
		})
	}
}

func GetTagsHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query("SELECT id, name, created_at FROM tags ORDER BY name")
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to fetch tags"})
			return
		}
		defer rows.Close()

		var tags []Tag
		for rows.Next() {
			var tag Tag
			if err := rows.Scan(&tag.ID, &tag.Name, &tag.CreatedAt); err != nil {
				continue
			}
			tags = append(tags, tag)
		}

		c.JSON(http.StatusOK, tags)
	}
}

func CreateTagHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Name string `json:"name" binding:"required"`
		}

		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid request"})
			return
		}

		id := uuid.New().String()
		var tag Tag
		err := db.QueryRow(`
			INSERT INTO tags (id, name, created_at) VALUES ($1, $2, $3)
			ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
			RETURNING id, name, created_at
		`, id, req.Name, time.Now()).Scan(&tag.ID, &tag.Name, &tag.CreatedAt)

		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to create tag"})
			return
		}

		c.JSON(http.StatusCreated, tag)
	}
}

func getFileExtension(filename string) string {
	parts := strings.Split(filename, ".")
	if len(parts) > 1 {
		return "." + parts[len(parts)-1]
	}
	return ""
}
