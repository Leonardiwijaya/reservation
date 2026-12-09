package model

import "time"

type RefreshToken struct {
	ID                string     `gorm:"type:uuid;primaryKey;default:uuidv7()"`
	UserID            string     `gorm:"type:uuid;not null;index:idx_refresh_tokens_user_id"`
	TokenHash         string     `gorm:"type:text;not null;unique"`
	FamilyID          string     `gorm:"type:uuid;not null;default:uuidv7();index:idx_refresh_tokens_family_id"`
	ExpiresAt         time.Time  `gorm:"not null;index:idx_refresh_tokens_expires_at"`
	RevokedAt         *time.Time `gorm:""`
	ReplacedByTokenID *string    `gorm:"type:uuid"`
	CreatedAt         time.Time  `gorm:"not null;default:now()"`
}

func (RefreshToken) TableName() string {
	return "refresh_tokens"
}
