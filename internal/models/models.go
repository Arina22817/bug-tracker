package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	Name  string `gorm:"size:128;not null" json:"name"`
	Role  string `gorm:"size:64;not null" json:"role"`
	Email string `gorm:"unique;not null" json:"email"`
}

type Ticket struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Title       string         `gorm:"size:255;not null" json:"title" binding:"required"`
	Description string         `gorm:"type:text" json:"description"`
	Severity    string         `gorm:"size:32;not null" json:"severity" binding:"required"`
	Status      string         `gorm:"size:32;default:'New'" json:"status"` // ЗДЕСЬ: С большой буквы!
	AuthorID    uint           `json:"author_id" binding:"required"`
	Author      User           `gorm:"foreignKey:AuthorID"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type TicketHistory struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TicketID  uint      `json:"ticket_id"`
	OldStatus string    `gorm:"size:32" json:"old_status"`
	NewStatus string    `gorm:"size:32" json:"new_status"`
	ChangedBy string    `gorm:"size:128" json:"changed_by"`
	ChangedAt time.Time `json:"changed_at"`
}
