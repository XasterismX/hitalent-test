package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/rodionkiselev/org-api/internal/domain"
	"github.com/rodionkiselev/org-api/internal/repository"
)

type CreateEmployeeInput struct {
	FullName string     `json:"full_name"`
	Position string     `json:"position"`
	HiredAt  *time.Time `json:"hired_at"`
}

type EmployeeService interface {
	Create(deptID uint, input CreateEmployeeInput) (*domain.Employee, error)
}

type employeeService struct {
	empRepo  repository.EmployeeRepository
}

func NewEmployeeService(empRepo repository.EmployeeRepository) EmployeeService {
	return &employeeService{empRepo: empRepo}
}

func (s *employeeService) Create(deptID uint, input CreateEmployeeInput) (*domain.Employee, error) {
	exists, err := s.empRepo.DepartmentExists(deptID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("%w: department", domain.ErrNotFound)
	}

	fullName := strings.TrimSpace(input.FullName)
	if fullName == "" {
		return nil, fmt.Errorf("%w: full_name is required", domain.ErrBadRequest)
	}
	if len(fullName) > 200 {
		return nil, fmt.Errorf("%w: full_name too long", domain.ErrBadRequest)
	}

	position := strings.TrimSpace(input.Position)
	if position == "" {
		return nil, fmt.Errorf("%w: position is required", domain.ErrBadRequest)
	}
	if len(position) > 200 {
		return nil, fmt.Errorf("%w: position too long", domain.ErrBadRequest)
	}

	emp := &domain.Employee{
		DepartmentID: deptID,
		FullName:     fullName,
		Position:     position,
		HiredAt:      input.HiredAt,
	}
	if err := s.empRepo.Create(emp); err != nil {
		return nil, err
	}
	return emp, nil
}
