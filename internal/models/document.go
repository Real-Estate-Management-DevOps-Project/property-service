package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DocumentType string

const (
	DocTypeTitleDeed   DocumentType = "title_deed"
	DocTypeFloorPlan   DocumentType = "floor_plan"
	DocTypeBluePrint   DocumentType = "blueprint"
	DocTypeCertificate DocumentType = "certificate"
	DocTypeContract    DocumentType = "contract"
	DocTypeOther       DocumentType = "other"
)

type Document struct {
	ID         uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	PropertyID uuid.UUID `gorm:"type:uuid;not null;index" json:"property_id"`

	Type     DocumentType `gorm:"type:varchar(50);not null" json:"type"`
	Title    string       `gorm:"size:255;not null" json:"title"`
	URL      string       `gorm:"size:500;not null" json:"url"`
	FileName string       `gorm:"size:255" json:"file_name"`
	FileSize *int64       `json:"file_size"`
	MimeType string       `gorm:"size:100" json:"mime_type"`

	UploadedBy uuid.UUID `gorm:"type:uuid" json:"uploaded_by"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Property Property `gorm:"foreignKey:PropertyID" json:"-"`
}

func (Document) TableName() string {
	return "documents"
}
