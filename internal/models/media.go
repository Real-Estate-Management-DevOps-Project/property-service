package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MediaType string

const (
	MediaTypeImage MediaType = "image"
	MediaTypeVideo MediaType = "video"
	MediaType360   MediaType = "360"
)

type Media struct {
	ID         uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	PropertyID *uuid.UUID `gorm:"type:uuid;index" json:"property_id,omitempty"`
	UnitID     *uuid.UUID `gorm:"type:uuid;index" json:"unit_id,omitempty"`

	Type         MediaType `gorm:"type:varchar(50);not null" json:"type"`
	URL          string    `gorm:"size:500;not null" json:"url"`
	ThumbnailURL string    `gorm:"size:500" json:"thumbnail_url"`
	Title        string    `gorm:"size:255" json:"title"`
	Description  string    `gorm:"type:text" json:"description"`
	DisplayOrder int       `gorm:"default:0" json:"display_order"`
	IsPrimary    bool      `gorm:"default:false" json:"is_primary"`

	FileSize *int64 `json:"file_size"`
	Width    *int   `json:"width"`
	Height   *int   `json:"height"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Media) TableName() string {
	return "media"
}
