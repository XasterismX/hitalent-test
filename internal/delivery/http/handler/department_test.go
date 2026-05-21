package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rodionkiselev/org-api/internal/delivery/http/handler"
	"github.com/rodionkiselev/org-api/internal/domain"
	"github.com/rodionkiselev/org-api/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- stub service ---

type stubDeptService struct {
	createFn func(input service.CreateDepartmentInput) (*domain.Department, error)
	getFn    func(id uint, opts service.GetDepartmentOptions) (*domain.Department, error)
	updateFn func(id uint, input service.UpdateDepartmentInput) (*domain.Department, error)
	deleteFn func(id uint, opts service.DeleteDepartmentOptions) error
}

func (s *stubDeptService) Create(input service.CreateDepartmentInput) (*domain.Department, error) {
	return s.createFn(input)
}
func (s *stubDeptService) Get(id uint, opts service.GetDepartmentOptions) (*domain.Department, error) {
	return s.getFn(id, opts)
}
func (s *stubDeptService) Update(id uint, input service.UpdateDepartmentInput) (*domain.Department, error) {
	return s.updateFn(id, input)
}
func (s *stubDeptService) Delete(id uint, opts service.DeleteDepartmentOptions) error {
	return s.deleteFn(id, opts)
}

// --- tests ---

func TestCreateDepartment_201(t *testing.T) {
	svc := &stubDeptService{
		createFn: func(input service.CreateDepartmentInput) (*domain.Department, error) {
			return &domain.Department{ID: 1, Name: input.Name}, nil
		},
	}
	h := handler.NewDepartmentHandler(svc)

	body := bytes.NewBufferString(`{"name":"Engineering"}`)
	req := httptest.NewRequest(http.MethodPost, "/departments/", body)
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)

	var dept domain.Department
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&dept))
	assert.Equal(t, "Engineering", dept.Name)
}

func TestCreateDepartment_ConflictDuplicate(t *testing.T) {
	svc := &stubDeptService{
		createFn: func(input service.CreateDepartmentInput) (*domain.Department, error) {
			return nil, domain.ErrDuplicateName
		},
	}
	h := handler.NewDepartmentHandler(svc)

	body := bytes.NewBufferString(`{"name":"Engineering"}`)
	req := httptest.NewRequest(http.MethodPost, "/departments/", body)
	rec := httptest.NewRecorder()

	h.Create(rec, req)
	assert.Equal(t, http.StatusConflict, rec.Code)
}

func TestGetDepartment_404(t *testing.T) {
	svc := &stubDeptService{
		getFn: func(id uint, opts service.GetDepartmentOptions) (*domain.Department, error) {
			return nil, domain.ErrNotFound
		},
	}
	h := handler.NewDepartmentHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /departments/{id}", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/departments/999", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestDeleteDepartment_NoContent(t *testing.T) {
	svc := &stubDeptService{
		deleteFn: func(id uint, opts service.DeleteDepartmentOptions) error {
			return nil
		},
	}
	h := handler.NewDepartmentHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /departments/{id}", h.Delete)

	req := httptest.NewRequest(http.MethodDelete, "/departments/1?mode=cascade", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestDeleteDepartment_MissingMode(t *testing.T) {
	svc := &stubDeptService{
		deleteFn: func(id uint, opts service.DeleteDepartmentOptions) error { return nil },
	}
	h := handler.NewDepartmentHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /departments/{id}", h.Delete)

	req := httptest.NewRequest(http.MethodDelete, "/departments/1", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
