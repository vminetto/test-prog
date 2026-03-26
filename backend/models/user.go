package models

import "time"

type UserRole string

const (
	RoleAdmin        UserRole = "admin"
	RoleCompany      UserRole = "company"
	RoleProfessional UserRole = "professional"
)

type User struct {
	ID          uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Email       string    `json:"email" gorm:"unique;not null"`
	Password    string    `json:"-" gorm:"not null"`
	Role        UserRole  `json:"role" gorm:"type:varchar(20);default:professional"`
	Name        string    `json:"name"`
	Phone       string    `json:"phone"`
	CompanyName string    `json:"company_name"`
	Cnpj        string    `json:"cnpj" gorm:"column:cnpj"`
	LinkedIn    string    `json:"linkedin"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Jobs         []Job         `json:"jobs,omitempty" gorm:"foreignKey:UserID"`
	Applications []Application `json:"applications,omitempty" gorm:"foreignKey:UserID"`
}
