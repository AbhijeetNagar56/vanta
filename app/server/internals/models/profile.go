package models

import (
	"time"

	"github.com/google/uuid"
)

type Profile struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID    uuid.UUID `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	Username  string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
	FullName  string    `gorm:"type:varchar(100);not null;default:''" json:"full_name"`
	Bio       string    `gorm:"type:text;not null;default:''" json:"bio"`
	AvatarURL string    `gorm:"type:text;not null;default:''" json:"avatar_url"`
	Location  string    `gorm:"type:varchar(100);not null;default:''" json:"location"`
	Website   string    `gorm:"type:varchar(255);not null;default:''" json:"website"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type UpdateProfileRequest struct {
	FullName  *string `json:"full_name,omitempty" binding:"omitempty,max=100"`
	Bio       *string `json:"bio,omitempty" binding:"omitempty,max=1000"`
	AvatarURL *string `json:"avatar_url,omitempty" binding:"omitempty"`
	Location  *string `json:"location,omitempty" binding:"omitempty,max=100"`
	Website   *string `json:"website,omitempty" binding:"omitempty,max=255"`
}

type ProfileResponse struct {
	ID          uuid.UUID       `json:"id"`
	UserID      uuid.UUID       `json:"user_id"`
	Username    string          `json:"username"`
	FullName    string          `json:"full_name"`
	Bio         string          `json:"bio"`
	AvatarURL   string          `json:"avatar_url"`
	Location    string          `json:"location"`
	Website     string          `json:"website"`
	SocialLinks []SocialLinkDTO `json:"social_links"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}
