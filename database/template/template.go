package template

import (
	"time"
	"uuid"

	"gorm.io/gorm"
)

type DefaultModel struct {
	ID        uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `sql:"index" json:"deleted_at"`
}

func (m *DefaultModel) BeforeCreate(tx *gorm.Tx) error {
	if m.ID == uuid.Nil() {
		m.ID = uuid.NewV7()
	}
	return nil
}

type SecondDefaultModel struct {
	ID        uint       `json:"id"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `sql:"index" json:"deleted_at"`
}
