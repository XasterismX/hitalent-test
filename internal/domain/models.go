package domain

import "time"

type Department struct {
	ID        uint        `json:"id" gorm:"primaryKey"`
	Name      string      `json:"name" gorm:"not null"`
	ParentID  *uint       `json:"parent_id" gorm:"index"`
	CreatedAt time.Time   `json:"created_at"`
	Parent    *Department `json:"-" gorm:"foreignKey:ParentID"`
	Children  []Department `json:"children,omitempty" gorm:"foreignKey:ParentID"`
	Employees []Employee  `json:"employees,omitempty" gorm:"foreignKey:DepartmentID"`
}

type Employee struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	DepartmentID uint      `json:"department_id" gorm:"not null;index"`
	FullName     string    `json:"full_name" gorm:"not null"`
	Position     string    `json:"position" gorm:"not null"`
	HiredAt      *time.Time `json:"hired_at"`
	CreatedAt    time.Time `json:"created_at"`
}
