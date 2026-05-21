package mocks

import (
	"github.com/rodionkiselev/org-api/internal/domain"
)

// DepartmentRepositoryMock is a simple manual mock.
type DepartmentRepositoryMock struct {
	CreateFn                  func(dept *domain.Department) error
	GetByIDFn                 func(id uint) (*domain.Department, error)
	GetTreeFn                 func(id uint, depth int, includeEmployees bool) (*domain.Department, error)
	UpdateFn                  func(dept *domain.Department) error
	DeleteFn                  func(id uint) error
	ExistsByNameAndParentFn   func(name string, parentID *uint, excludeID *uint) (bool, error)
	IsDescendantFn            func(ancestorID, candidateID uint) (bool, error)
	GetDescendantIDsFn        func(id uint) ([]uint, error)
	ReassignEmployeesFn       func(fromDeptIDs []uint, toDeptID uint) error
	DeleteEmployeesByDeptIDsFn func(deptIDs []uint) error
	DeleteByIDsFn             func(ids []uint) error
}

func (m *DepartmentRepositoryMock) Create(dept *domain.Department) error {
	return m.CreateFn(dept)
}
func (m *DepartmentRepositoryMock) GetByID(id uint) (*domain.Department, error) {
	return m.GetByIDFn(id)
}
func (m *DepartmentRepositoryMock) GetTree(id uint, depth int, includeEmployees bool) (*domain.Department, error) {
	return m.GetTreeFn(id, depth, includeEmployees)
}
func (m *DepartmentRepositoryMock) Update(dept *domain.Department) error {
	return m.UpdateFn(dept)
}
func (m *DepartmentRepositoryMock) Delete(id uint) error {
	return m.DeleteFn(id)
}
func (m *DepartmentRepositoryMock) ExistsByNameAndParent(name string, parentID *uint, excludeID *uint) (bool, error) {
	return m.ExistsByNameAndParentFn(name, parentID, excludeID)
}
func (m *DepartmentRepositoryMock) IsDescendant(ancestorID, candidateID uint) (bool, error) {
	return m.IsDescendantFn(ancestorID, candidateID)
}
func (m *DepartmentRepositoryMock) GetDescendantIDs(id uint) ([]uint, error) {
	return m.GetDescendantIDsFn(id)
}
func (m *DepartmentRepositoryMock) ReassignEmployees(fromDeptIDs []uint, toDeptID uint) error {
	return m.ReassignEmployeesFn(fromDeptIDs, toDeptID)
}
func (m *DepartmentRepositoryMock) DeleteEmployeesByDeptIDs(deptIDs []uint) error {
	return m.DeleteEmployeesByDeptIDsFn(deptIDs)
}
func (m *DepartmentRepositoryMock) DeleteByIDs(ids []uint) error {
	return m.DeleteByIDsFn(ids)
}
