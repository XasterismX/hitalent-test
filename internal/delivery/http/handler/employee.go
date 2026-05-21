package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/rodionkiselev/org-api/internal/domain"
	"github.com/rodionkiselev/org-api/internal/service"
)

type EmployeeHandler struct {
	svc service.EmployeeService
}

func NewEmployeeHandler(svc service.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{svc: svc}
}

// POST /departments/{id}/employees/
func (h *EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	deptID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || deptID == 0 {
		respondError(w, wrapBadRequest("invalid department id"))
		return
	}

	var raw struct {
		FullName string  `json:"full_name"`
		Position string  `json:"position"`
		HiredAt  *string `json:"hired_at"`
	}
	if err := decodeJSON(r, &raw); err != nil {
		respondError(w, wrapBadRequest("invalid json: "+err.Error()))
		return
	}

	input := service.CreateEmployeeInput{
		FullName: raw.FullName,
		Position: raw.Position,
	}

	if raw.HiredAt != nil {
		t, err := time.Parse("2006-01-02", *raw.HiredAt)
		if err != nil {
			respondError(w, wrapBadRequest("hired_at must be YYYY-MM-DD"))
			return
		}
		input.HiredAt = &t
	}

	emp, err := h.svc.Create(uint(deptID), input)
	if err != nil {
		respondError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, emp)
}

func wrapBadRequest(msg string) error {
	return fmt.Errorf("%w: %s", domain.ErrBadRequest, msg)
}
