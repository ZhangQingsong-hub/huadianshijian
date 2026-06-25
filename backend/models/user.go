package models

import "time"

type User struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Username    string    `gorm:"size:50;not null" json:"username"`
	PasswordHash string   `gorm:"size:255;not null" json:"-"`
	Phone       string    `gorm:"size:20;uniqueIndex;not null" json:"phone"`
	Avatar      string    `gorm:"size:500;default:''" json:"avatar"`
	Points      int       `gorm:"default:0" json:"points"`
	MemberLevel uint8     `gorm:"default:0" json:"member_level"`
	Role        string    `gorm:"size:20;default:user" json:"role"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}
