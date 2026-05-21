package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/rodionkiselev/org-api/internal/service"
)

type DepartmentHandler struct {
	svc service.DepartmentService
}

func NewDepartmentHandler(svc service.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{svc: svc}
}

// POST /departments/
func (h *DepartmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input service.CreateDepartmentInput
	if err := decodeJSON(r, &input); err != nil {
		respondError(w, wrapBadRequest("invalid json: "+err.Error()))
		return
	}

	dept, err := h.svc.Create(input)
	if err != nil {
		respondError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, dept)
}

// GET /departments/{id}
func (h *DepartmentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathIDParam(r, w)
	if !ok {
		return
	}

	depth := queryInt(r, "depth", 1)
	if depth < 1 {
		depth = 1
	}
	if depth > 5 {
		depth = 5
	}

	inclStr := r.URL.Query().Get("include_employees")
	includeEmployees := true
	if strings.EqualFold(inclStr, "false") {
		includeEmployees = false
	}

	dept, err := h.svc.Get(id, service.GetDepartmentOptions{
		Depth:            depth,
		IncludeEmployees: includeEmployees,
	})
	if err != nil {
		respondError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, dept)
}

// PATCH /departments/{id}
func (h *DepartmentHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathIDParam(r, w)
	if !ok {
		return
	}

	// Use raw map to detect explicit null for parent_id
	var raw map[string]any
	if err := decodeJSON(r, &raw); err != nil {
		respondError(w, wrapBadRequest("invalid json: "+err.Error()))
		return
	}

	input := service.UpdateDepartmentInput{}

	if v, exists := raw["name"]; exists {
		if s, ok := v.(string); ok {
			input.Name = &s
		}
	}

	if v, exists := raw["parent_id"]; exists {
		if v == nil {
			input.ClearParent = true
		} else {
			switch pv := v.(type) {
			case float64:
				pid := uint(pv)
				input.ParentID = &pid
			}
		}
	}

	dept, err := h.svc.Update(id, input)
	if err != nil {
		respondError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, dept)
}

// DELETE /departments/{id}
func (h *DepartmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathIDParam(r, w)
	if !ok {
		return
	}

	mode := r.URL.Query().Get("mode")
	if mode == "" {
		respondError(w, wrapBadRequest("mode query param is required (cascade|reassign)"))
		return
	}

	opts := service.DeleteDepartmentOptions{Mode: mode}

	if reassignStr := r.URL.Query().Get("reassign_to_department_id"); reassignStr != "" {
		rid, err := strconv.ParseUint(reassignStr, 10, 64)
		if err != nil {
			respondError(w, wrapBadRequest("invalid reassign_to_department_id"))
			return
		}
		rid32 := uint(rid)
		opts.ReassignToDepartmentID = &rid32
	}

	if err := h.svc.Delete(id, opts); err != nil {
		respondError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// helpers

func pathIDParam(r *http.Request, w http.ResponseWriter) (uint, bool) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id == 0 {
		respondError(w, wrapBadRequest("invalid id"))
		return 0, false
	}
	return uint(id), true
}

func queryInt(r *http.Request, key string, def int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
