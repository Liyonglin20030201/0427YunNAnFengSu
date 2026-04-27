package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	Username     string         `json:"username" gorm:"uniqueIndex;size:50;not null"`
	Password     string         `json:"-" gorm:"size:255;not null"`
	Email        string         `json:"email" gorm:"size:100"`
	Nickname     string         `json:"nickname" gorm:"size:50"`
	Avatar       string         `json:"avatar" gorm:"size:255"`
	Role         string         `json:"role" gorm:"size:20;default:'user'"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
	Comments     []Comment      `json:"comments,omitempty" gorm:"foreignKey:UserID"`
	Ratings      []Rating       `json:"ratings,omitempty" gorm:"foreignKey:UserID"`
}

type Category struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"uniqueIndex;size:50;not null"`
	Slug        string    `json:"slug" gorm:"uniqueIndex;size:50;not null"`
	Description string    `json:"description" gorm:"size:500"`
	Icon        string    `json:"icon" gorm:"size:100"`
	Sort        int       `json:"sort" gorm:"default:0"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Customs     []Custom  `json:"customs,omitempty" gorm:"foreignKey:CategoryID"`
}

type Custom struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Title       string         `json:"title" gorm:"size:200;not null"`
	Slug        string         `json:"slug" gorm:"uniqueIndex;size:200;not null"`
	CategoryID  uint           `json:"category_id" gorm:"not null;index"`
	Category    Category       `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	Description string         `json:"description" gorm:"type:text"`
	Content     string         `json:"content" gorm:"type:text"`
	Image       string         `json:"image" gorm:"size:500"`
	Images      string         `json:"images" gorm:"type:text"`
	Location    string         `json:"location" gorm:"size:100"`
	EthnicGroup string         `json:"ethnic_group" gorm:"size:50"`
	Status      string         `json:"status" gorm:"size:20;default:'draft'"`
	ViewCount   int64          `json:"view_count" gorm:"default:0"`
	Rating      float64        `json:"rating" gorm:"default:0"`
	RatingCount int64          `json:"rating_count" gorm:"default:0"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	Comments    []Comment      `json:"comments,omitempty" gorm:"foreignKey:CustomID"`
	Ratings     []Rating       `json:"ratings,omitempty" gorm:"foreignKey:CustomID"`
}

type Comment struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	CustomID  uint           `json:"custom_id" gorm:"not null;index"`
	Custom    Custom         `json:"custom,omitempty" gorm:"foreignKey:CustomID"`
	UserID    uint           `json:"user_id" gorm:"not null;index"`
	User      User           `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Content   string         `json:"content" gorm:"type:text;not null"`
	ParentID  *uint          `json:"parent_id" gorm:"index"`
	Parent    *Comment       `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Status    string         `json:"status" gorm:"size:20;default:'pending'"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	Replies   []Comment      `json:"replies,omitempty" gorm:"foreignKey:ParentID"`
}

type Rating struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	CustomID  uint      `json:"custom_id" gorm:"not null;index"`
	Custom    Custom    `json:"custom,omitempty" gorm:"foreignKey:CustomID"`
	UserID    uint      `json:"user_id" gorm:"not null;index"`
	User      User      `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Score     int       `json:"score" gorm:"not null;check:score >= 1 AND score <= 5"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Event struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Title       string         `json:"title" gorm:"size:200;not null"`
	Description string         `json:"description" gorm:"type:text"`
	CustomID    *uint          `json:"custom_id" gorm:"index"`
	Custom      *Custom        `json:"custom,omitempty" gorm:"foreignKey:CustomID"`
	StartDate   time.Time      `json:"start_date" gorm:"not null;index"`
	EndDate     time.Time      `json:"end_date" gorm:"index"`
	Location    string         `json:"location" gorm:"size:200"`
	Image       string         `json:"image" gorm:"size:500"`
	Status      string         `json:"status" gorm:"size:20;default:'active'"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}
