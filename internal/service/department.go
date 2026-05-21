package service

import (
	"fmt"
	"strings"

	"github.com/rodionkiselev/org-api/internal/domain"
	"github.com/rodionkiselev/org-api/internal/repository"
)

const (
	maxDepth = 5
)

type CreateDepartmentInput struct {
	Name     string `json:"name"`
	ParentID *uint  `json:"parent_id"`
}

type UpdateDepartmentInput struct {
	Name     *string `json:"name"`
	ParentID *uint   `json:"parent_id"`
	ClearParent bool  // true if parent_id was explicitly set to null
}

type GetDepartmentOptions struct {
	Depth            int
	IncludeEmployees bool
}

type DeleteDepartmentOptions struct {
	Mode                   string // "cascade" | "reassign"
	ReassignToDepartmentID *uint
}

type DepartmentService interface {
	Create(input CreateDepartmentInput) (*domain.Department, error)
	Get(id uint, opts GetDepartmentOptions) (*domain.Department, error)
	Update(id uint, input UpdateDepartmentInput) (*domain.Department, error)
	Delete(id uint, opts DeleteDepartmentOptions) error
}

type departmentService struct {
	deptRepo repository.DepartmentRepository
}

func NewDepartmentService(deptRepo repository.DepartmentRepository) DepartmentService {
	return &departmentService{deptRepo: deptRepo}
}

func (s *departmentService) Create(input CreateDepartmentInput) (*domain.Department, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: name is required", domain.ErrBadRequest)
	}
	if len(name) > 200 {
		return nil, fmt.Errorf("%w: name too long", domain.ErrBadRequest)
	}

	// Check parent exists if provided
	if input.ParentID != nil {
		if _, err := s.deptRepo.GetByID(*input.ParentID); err != nil {
			return nil, fmt.Errorf("%w: parent department", domain.ErrNotFound)
		}
	}

	// Uniqueness check within same parent
	exists, err := s.deptRepo.ExistsByNameAndParent(name, input.ParentID, nil)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrDuplicateName
	}

	dept := &domain.Department{
		Name:     name,
		ParentID: input.ParentID,
	}
	if err := s.deptRepo.Create(dept); err != nil {
		return nil, err
	}
	return dept, nil
}

func (s *departmentService) Get(id uint, opts GetDepartmentOptions) (*domain.Department, error) {
	depth := opts.Depth
	if depth < 1 {
		depth = 1
	}
	if depth > maxDepth {
		depth = maxDepth
	}
	return s.deptRepo.GetTree(id, depth, opts.IncludeEmployees)
}

func (s *departmentService) Update(id uint, input UpdateDepartmentInput) (*domain.Department, error) {
	dept, err := s.deptRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, fmt.Errorf("%w: name cannot be empty", domain.ErrBadRequest)
		}
		if len(name) > 200 {
			return nil, fmt.Errorf("%w: name too long", domain.ErrBadRequest)
		}
		dept.Name = name
	}

	newParentID := dept.ParentID
	if input.ClearParent {
		newParentID = nil
	} else if input.ParentID != nil {
		newParentID = input.ParentID
	}

	// Validate new parent
	if newParentID != nil {
		if *newParentID == id {
			return nil, domain.ErrSelfParent
		}

		// Ensure new parent exists
		if _, err := s.deptRepo.GetByID(*newParentID); err != nil {
			return nil, fmt.Errorf("%w: parent department", domain.ErrNotFound)
		}

		// Prevent cyclic tree: newParent must not be a descendant of current dept
		isDesc, err := s.deptRepo.IsDescendant(id, *newParentID)
		if err != nil {
			return nil, err
		}
		if isDesc {
			return nil, domain.ErrCyclicTree
		}
	}

	// Uniqueness check
	excludeID := dept.ID
	exists, err := s.deptRepo.ExistsByNameAndParent(dept.Name, newParentID, &excludeID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrDuplicateName
	}

	dept.ParentID = newParentID
	if err := s.deptRepo.Update(dept); err != nil {
		return nil, err
	}
	return dept, nil
}

func (s *departmentService) Delete(id uint, opts DeleteDepartmentOptions) error {
	if _, err := s.deptRepo.GetByID(id); err != nil {
		return err
	}

	switch opts.Mode {
	case "cascade":
		return s.deleteCascade(id)
	case "reassign":
		if opts.ReassignToDepartmentID == nil {
			return domain.ErrMissingReassign
		}
		return s.deleteReassign(id, *opts.ReassignToDepartmentID)
	default:
		return fmt.Errorf("%w: mode must be 'cascade' or 'reassign'", domain.ErrBadRequest)
	}
}

func (s *departmentService) deleteCascade(id uint) error {
	descendants, err := s.deptRepo.GetDescendantIDs(id)
	if err != nil {
		return err
	}

	allIDs := append(descendants, id)

	if err := s.deptRepo.DeleteEmployeesByDeptIDs(allIDs); err != nil {
		return err
	}
	// Delete children first (leaves → root), then root
	if len(descendants) > 0 {
		if err := s.deptRepo.DeleteByIDs(descendants); err != nil {
			return err
		}
	}
	return s.deptRepo.Delete(id)
}

func (s *departmentService) deleteReassign(id uint, toDeptID uint) error {
	if _, err := s.deptRepo.GetByID(toDeptID); err != nil {
		return fmt.Errorf("%w: reassign target department", domain.ErrNotFound)
	}

	descendants, err := s.deptRepo.GetDescendantIDs(id)
	if err != nil {
		return err
	}
	allIDs := append(descendants, id)

	// Reassign employees of ALL affected departments to target
	if err := s.deptRepo.ReassignEmployees(allIDs, toDeptID); err != nil {
		return err
	}

	// Delete children subtree first, then the dept itself
	if len(descendants) > 0 {
		if err := s.deptRepo.DeleteByIDs(descendants); err != nil {
			return err
		}
	}
	return s.deptRepo.Delete(id)
}
