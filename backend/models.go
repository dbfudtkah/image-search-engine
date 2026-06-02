package main

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type Image struct {
	ID               string          `json:"id"`
	Filename         string          `json:"filename"`
	OriginalFilename string          `json:"originalFilename"`
	FilePath         string          `json:"filePath"`
	FileSize         int64           `json:"fileSize"`
	Width            int             `json:"width"`
	Height           int             `json:"height"`
	MimeType         string          `json:"mimeType"`
	Duration         int             `json:"duration,omitempty"`
	CreatedAt        time.Time       `json:"createdAt"`
	UpdatedAt        time.Time       `json:"updatedAt"`
	ExifData         json.RawMessage `json:"exifData,omitempty"`
	Tags             []Tag           `json:"tags,omitempty"`
}

type Tag struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

type SearchQuery struct {
	Keyword   string    `form:"q"`
	StartDate time.Time `form:"startDate"`
	EndDate   time.Time `form:"endDate"`
	MinWidth  int       `form:"minWidth"`
	MaxWidth  int       `form:"maxWidth"`
	MinHeight int       `form:"minHeight"`
	MaxHeight int       `form:"maxHeight"`
	MinSize   int64     `form:"minSize"`
	MaxSize   int64     `form:"maxSize"`
	Tags      []string  `form:"tags"`
	MimeType  string    `form:"mimeType"`
	Page      int       `form:"page" binding:"min=1"`
	PageSize  int       `form:"pageSize" binding:"min=1,max=100"`
}

type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"pageSize"`
	TotalPages int64       `json:"totalPages"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

// Scan implements sql.Scanner interface for json.RawMessage
func (r *json.RawMessage) Scan(value interface{}) error {
	bytes, _ := value.([]byte)
	*r = append((*r)[0:0], bytes...)
	return nil
}

// Value implements driver.Valuer interface for json.RawMessage
func (r json.RawMessage) Value() (driver.Value, error) {
	if len(r) == 0 {
		return nil, nil
	}
	return string(r), nil
}
