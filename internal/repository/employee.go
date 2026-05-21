package repository

import (
	"errors"

	"github.com/rodionkiselev/org-api/internal/domain"
	"gorm.io/gorm"
)

type employeeRepo struct {
	db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) EmployeeRepository {
	return &employeeRepo{db: db}
}

func (r *employeeRepo) Create(emp *domain.Employee) error {
	return r.db.Create(emp).Error
}

func (r *employeeRepo) DepartmentExists(id uint) (bool, error) {
	var dept domain.Department
	err := r.db.First(&dept, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
