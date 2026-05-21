package repository

import (
	"errors"
	"fmt"

	"github.com/rodionkiselev/org-api/internal/domain"
	"gorm.io/gorm"
)

type departmentRepo struct {
	db *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) DepartmentRepository {
	return &departmentRepo{db: db}
}

func (r *departmentRepo) Create(dept *domain.Department) error {
	return r.db.Create(dept).Error
}

func (r *departmentRepo) GetByID(id uint) (*domain.Department, error) {
	var dept domain.Department
	if err := r.db.First(&dept, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &dept, nil
}

func (r *departmentRepo) GetTree(id uint, depth int, includeEmployees bool) (*domain.Department, error) {
	var root domain.Department
	if err := r.db.First(&root, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	if includeEmployees {
		if err := r.db.Where("department_id = ?", id).Order("created_at asc").Find(&root.Employees).Error; err != nil {
			return nil, err
		}
	}

	if depth > 1 {
		if err := r.loadChildren(r.db, &root, depth-1, includeEmployees); err != nil {
			return nil, err
		}
	}

	return &root, nil
}

func (r *departmentRepo) loadChildren(db *gorm.DB, dept *domain.Department, remaining int, includeEmployees bool) error {
	var children []domain.Department
	if err := db.Where("parent_id = ?", dept.ID).Find(&children).Error; err != nil {
		return err
	}

	for i := range children {
		if includeEmployees {
			if err := db.Where("department_id = ?", children[i].ID).Order("created_at asc").Find(&children[i].Employees).Error; err != nil {
				return err
			}
		}
		if remaining > 1 {
			if err := r.loadChildren(db, &children[i], remaining-1, includeEmployees); err != nil {
				return err
			}
		}
	}

	dept.Children = children
	return nil
}

func (r *departmentRepo) Update(dept *domain.Department) error {
	return r.db.Save(dept).Error
}

func (r *departmentRepo) Delete(id uint) error {
	return r.db.Delete(&domain.Department{}, id).Error
}

func (r *departmentRepo) ExistsByNameAndParent(name string, parentID *uint, excludeID *uint) (bool, error) {
	query := r.db.Model(&domain.Department{}).Where("name = ?", name)

	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}

	if excludeID != nil {
		query = query.Where("id != ?", *excludeID)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// IsDescendant checks if candidateID is a descendant of ancestorID
func (r *departmentRepo) IsDescendant(ancestorID, candidateID uint) (bool, error) {
	ids, err := r.GetDescendantIDs(ancestorID)
	if err != nil {
		return false, err
	}
	for _, id := range ids {
		if id == candidateID {
			return true, nil
		}
	}
	return false, nil
}

// GetDescendantIDs returns all descendant department IDs (not including self)
func (r *departmentRepo) GetDescendantIDs(id uint) ([]uint, error) {
	var result []uint
	if err := r.collectDescendants(id, &result); err != nil {
		return nil, fmt.Errorf("collectDescendants: %w", err)
	}
	return result, nil
}

func (r *departmentRepo) collectDescendants(id uint, acc *[]uint) error {
	var children []domain.Department
	if err := r.db.Where("parent_id = ?", id).Find(&children).Error; err != nil {
		return err
	}
	for _, c := range children {
		*acc = append(*acc, c.ID)
		if err := r.collectDescendants(c.ID, acc); err != nil {
			return err
		}
	}
	return nil
}

func (r *departmentRepo) ReassignEmployees(fromDeptIDs []uint, toDeptID uint) error {
	return r.db.Model(&domain.Employee{}).
		Where("department_id IN ?", fromDeptIDs).
		Update("department_id", toDeptID).Error
}

func (r *departmentRepo) DeleteEmployeesByDeptIDs(deptIDs []uint) error {
	return r.db.Where("department_id IN ?", deptIDs).Delete(&domain.Employee{}).Error
}

func (r *departmentRepo) DeleteByIDs(ids []uint) error {
	return r.db.Where("id IN ?", ids).Delete(&domain.Department{}).Error
}
