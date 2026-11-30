package database

import (
	"time"

	"gorm.io/gorm"
)

// Model is the base for every entity: id + timestamps.
type Model struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SoftDeletes adds a nullable deleted_at column. With it embedded, db.Delete()
// only sets deleted_at and normal queries hide those rows
// (use db.Unscoped() to include them or to hard-delete).
//
// Toggle per entity by commenting/uncommenting the embed line:
//
//	type Post struct {
//	    database.Model
//	    database.SoftDeletes // <- comment this line to disable soft delete
//	    Title string
//	}
type SoftDeletes struct {
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
