package domain

import (
	"time"

	"gorm.io/gorm"
)

const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

type User struct {
	ID           uint   `gorm:"primaryKey"`
	Email        string `gorm:"size:320;not null;uniqueIndex"`
	DisplayName  string `gorm:"size:80;not null"`
	PasswordHash string `gorm:"type:text;not null"`
	Role         string `gorm:"size:16;not null;default:user;index"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Link struct {
	ID             uint   `gorm:"primaryKey"`
	Code           string `gorm:"size:16;not null;uniqueIndex"`
	LongURL        string `gorm:"type:text;not null"`
	OwnerID        uint   `gorm:"not null;index"`
	Owner          User   `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	IsActive       bool   `gorm:"not null;default:true;index"`
	IsCustomAlias  bool   `gorm:"not null;default:false"`
	ExpiresAt      *time.Time
	LastModifiedBy uint   `gorm:"not null"`
	Version        uint64 `gorm:"not null;default:1"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      gorm.DeletedAt `gorm:"index"`
}

type ClickEvent struct {
	ID         uint      `gorm:"primaryKey"`
	EventID    string    `gorm:"size:36;not null;uniqueIndex"`
	LinkID     uint      `gorm:"not null;index"`
	Code       string    `gorm:"size:16;not null;index"`
	OwnerID    uint      `gorm:"not null;index"`
	OccurredAt time.Time `gorm:"not null;index"`
	RequestID  string    `gorm:"size:64;not null"`
	IPHash     string    `gorm:"size:64;not null"`
	UserAgent  string    `gorm:"type:text"`
	Referer    string    `gorm:"type:text"`
	CreatedAt  time.Time
}

type ClickAggregate struct {
	LinkID     uint   `gorm:"primaryKey"`
	Day        string `gorm:"size:10;primaryKey"`
	ClickCount int64  `gorm:"not null;default:0"`
	UpdatedAt  time.Time
}

func (l Link) EffectiveStatus(now time.Time) string {
	if l.IsActive && (l.ExpiresAt == nil || l.ExpiresAt.After(now)) {
		return "active"
	}
	if l.ExpiresAt != nil && !l.ExpiresAt.After(now) {
		return "expired"
	}
	return "disabled"
}
