package models

import (
	"time"
)

type User struct {
	ID        int        `gorm:"column:id;primary_key;AUTO_INCREMENT" json:"id"`
	Name      string     `gorm:"column:name" json:"name"`
	Email     string     `gorm:"column:email" json:"email"`
	Mobile    string     `gorm:"column:mobile" json:"mobile"`
	Password  string     `gorm:"column:password" json:"-"`
	Address   string     `gorm:"column:address" json:"address"`
	IsActive  bool       `gorm:"column:is_active" json:"is_active"`
	RoleId    int        `gorm:"role_id" json:"role_id"`
	CreatedAt *time.Time `gorm:"column:created_at;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt *time.Time `gorm:"column:updated_at;default:CURRENT_TIMESTAMP" json:"updated_at"`
	DeletedAt *time.Time `gorm:"column:deleted_at" json:"deleted_at"`
}

func (m *User) TableName() string {
	return "users"
}
