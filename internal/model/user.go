package model

import "time"

const (
	UserRoleAdmin    = "admin"
	UserRoleCustomer = "customer"
)

type User struct {
	ID        string    `json:"id" gorm:"type:uuid;default:uuidv7();primaryKey"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Role      string    `gorm:"type:varchar(20);not null;default:customer" json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
