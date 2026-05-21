package service_test

import (
	"errors"
	"testing"

	"github.com/rodionkiselev/org-api/internal/domain"
	"github.com/rodionkiselev/org-api/internal/service"
	"github.com/rodionkiselev/org-api/internal/service/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeRepo() *mocks.DepartmentRepositoryMock {
	return &mocks.DepartmentRepositoryMock{
		CreateFn: func(dept *domain.Department) error {
			dept.ID = 1
			return nil
		},
		ExistsByNameAndParentFn: func(name string, parentID *uint, excludeID *uint) (bool, error) {
			return false, nil
		},
		GetByIDFn: func(id uint) (*domain.Department, error) {
			return &domain.Department{ID: id, Name: "Test"}, nil
		},
	}
}

func TestCreate_Success(t *testing.T) {
	repo := makeRepo()
	svc := service.NewDepartmentService(repo)

	dept, err := svc.Create(service.CreateDepartmentInput{Name: "  Engineering  "})
	require.NoError(t, err)
	assert.Equal(t, "Engineering", dept.Name)
	assert.Equal(t, uint(1), dept.ID)
}

func TestCreate_EmptyName(t *testing.T) {
	svc := service.NewDepartmentService(makeRepo())

	_, err := svc.Create(service.CreateDepartmentInput{Name: "   "})
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrBadRequest))
}

func TestCreate_DuplicateName(t *testing.T) {
	repo := makeRepo()
	repo.ExistsByNameAndParentFn = func(name string, parentID *uint, excludeID *uint) (bool, error) {
		return true, nil
	}
	svc := service.NewDepartmentService(repo)

	_, err := svc.Create(service.CreateDepartmentInput{Name: "Engineering"})
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrDuplicateName))
}

func TestCreate_ParentNotFound(t *testing.T) {
	repo := makeRepo()
	repo.GetByIDFn = func(id uint) (*domain.Department, error) {
		return nil, domain.ErrNotFound
	}
	svc := service.NewDepartmentService(repo)

	pid := uint(99)
	_, err := svc.Create(service.CreateDepartmentInput{Name: "Backend", ParentID: &pid})
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrNotFound))
}

func TestUpdate_SelfParent(t *testing.T) {
	repo := makeRepo()
	repo.ExistsByNameAndParentFn = func(name string, parentID *uint, excludeID *uint) (bool, error) {
		return false, nil
	}
	svc := service.NewDepartmentService(repo)

	pid := uint(1)
	_, err := svc.Update(1, service.UpdateDepartmentInput{ParentID: &pid})
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrSelfParent))
}

func TestUpdate_CyclicTree(t *testing.T) {
	repo := makeRepo()
	repo.IsDescendantFn = func(ancestorID, candidateID uint) (bool, error) {
		return true, nil // new parent is descendant → cycle
	}
	repo.ExistsByNameAndParentFn = func(name string, parentID *uint, excludeID *uint) (bool, error) {
		return false, nil
	}
	svc := service.NewDepartmentService(repo)

	pid := uint(5)
	_, err := svc.Update(1, service.UpdateDepartmentInput{ParentID: &pid})
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrCyclicTree))
}

func TestDelete_CascadeNotFound(t *testing.T) {
	repo := makeRepo()
	repo.GetByIDFn = func(id uint) (*domain.Department, error) {
		return nil, domain.ErrNotFound
	}
	svc := service.NewDepartmentService(repo)

	err := svc.Delete(42, service.DeleteDepartmentOptions{Mode: "cascade"})
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrNotFound))
}

func TestDelete_ReassignMissingTarget(t *testing.T) {
	svc := service.NewDepartmentService(makeRepo())

	err := svc.Delete(1, service.DeleteDepartmentOptions{Mode: "reassign"})
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrMissingReassign))
}

func TestDelete_InvalidMode(t *testing.T) {
	svc := service.NewDepartmentService(makeRepo())

	err := svc.Delete(1, service.DeleteDepartmentOptions{Mode: "wrong"})
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrBadRequest))
}
