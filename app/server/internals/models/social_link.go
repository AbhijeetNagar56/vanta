package models

import (
	"time"

	"github.com/google/uuid"
)

type SocialLink struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Platform  string    `gorm:"type:varchar(50);not null" json:"platform"` // github, leetcode, codeforces, linkedin, portfolio, etc.
	URL       string    `gorm:"type:text;not null" json:"url"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type SocialLinkDTO struct {
	Platform string `json:"platform" binding:"required"`
	URL      string `json:"url" binding:"required,url"`
}

type UpdateSocialLinksRequest struct {
	Links []SocialLinkDTO `json:"links" binding:"required,dive"`
}
