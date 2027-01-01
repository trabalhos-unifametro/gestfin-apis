package models

import (
	"time"

	"gorm.io/gorm"
)

type Goals struct {
	gorm.Model
	ID           uint           `json:"id" gorm:"primaryKey"`
	Name         string         `gorm:"type:varchar(200)" json:"name"`
	Value        float64        `json:"value"`
	SavedValue   float64        `json:"saved_value"`
	Deadline     int            `json:"deadline"`
	DeadlineDate string         `gorm:"type:varchar(20)" json:"deadline_date"`
	Completed    bool           `json:"completed"`
	UserID       int            `rql:"filter" json:"user_id"`
	User         User           `gorm:"foreignKey:UserID" json:"-"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}

func (Goals) TableName() string {
	return "gestfin.goals"
}
