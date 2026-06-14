package models

import "time"

type File struct {
	ID          string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID      string    `gorm:"not null;index" json:"user_id"`
	Path        string    `gorm:"not null;index" json:"path"`
	Filename    string    `gorm:"not null" json:"filename"`
	Size        int64     `gorm:"not null" json:"size"`
	MimeType    string    `json:"mime_type"`
	Status      string    `gorm:"default:pending" json:"status"`
	ChunkSize   int       `gorm:"default:4194304" json:"chunk_size"`
	TotalChunks int       `json:"total_chunks"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Chunk struct {
	FileID     string `gorm:"type:uuid;primaryKey" json:"file_id"`
	ChunkIndex int    `gorm:"primaryKey" json:"chunk_index"`
	Size       int    `gorm:"not null" json:"size"`
}
