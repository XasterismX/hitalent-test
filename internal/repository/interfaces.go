package repository

import "github.com/rodionkiselev/org-api/internal/domain"

type DepartmentRepository interface {
	Create(dept *domain.Department) error
	GetByID(id uint) (*domain.Department, error)
	GetTree(id uint, depth int, includeEmployees bool) (*domain.Department, error)
	Update(dept *domain.Department) error
	Delete(id uint) error
	ExistsByNameAndParent(name string, parentID *uint, excludeID *uint) (bool, error)
	IsDescendant(ancestorID, candidateID uint) (bool, error)
	GetDescendantIDs(id uint) ([]uint, error)
	ReassignEmployees(fromDeptIDs []uint, toDeptID uint) error
	DeleteEmployeesByDeptIDs(deptIDs []uint) error
	DeleteByIDs(ids []uint) error
}

type EmployeeRepository interface {
	Create(emp *domain.Employee) error
	DepartmentExists(id uint) (bool, error)
}
