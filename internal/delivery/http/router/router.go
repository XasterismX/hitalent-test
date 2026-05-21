package router

import (
	"net/http"

	"github.com/rodionkiselev/org-api/internal/delivery/http/handler"
	"github.com/rodionkiselev/org-api/internal/delivery/http/middleware"
)

func New(deptH *handler.DepartmentHandler, empH *handler.EmployeeHandler) http.Handler {
	mux := http.NewServeMux()

	// Department routes
	mux.HandleFunc("POST /departments/", deptH.Create)
	mux.HandleFunc("GET /departments/{id}", deptH.Get)
	mux.HandleFunc("PATCH /departments/{id}", deptH.Update)
	mux.HandleFunc("DELETE /departments/{id}", deptH.Delete)

	// Employee routes
	mux.HandleFunc("POST /departments/{id}/employees/", empH.Create)

	return middleware.Logger(mux)
}
