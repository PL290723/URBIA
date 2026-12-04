package handlers

import (
	"github.com/gin-gonic/gin"

	"github.com/PL290723/URBIA/backend-go/internal/response"
	"github.com/PL290723/URBIA/backend-go/internal/services"
)

type ApoyoHandler struct {
	svc *services.ApoyoService
}

func NewApoyoHandler(svc *services.ApoyoService) *ApoyoHandler {
	return &ApoyoHandler{svc: svc}
}

// Apoyar: POST /api/v1/reportes/:id/apoyo — 201 si se agregó, 200 si ya lo apoyaba.
func (h *ApoyoHandler) Apoyar(c *gin.Context) {
	sesion, ok := sesionRequerida(c)
	if !ok {
		return
	}
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	a, err := h.svc.Apoyar(c.Request.Context(), sesion, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	if a.Cambio {
		response.Created(c, a)
		return
	}
	response.OK(c, a)
}

// Retirar: DELETE /api/v1/reportes/:id/apoyo — 200 aunque no lo apoyara (idempotente).
func (h *ApoyoHandler) Retirar(c *gin.Context) {
	sesion, ok := sesionRequerida(c)
	if !ok {
		return
	}
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	a, err := h.svc.Retirar(c.Request.Context(), sesion, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, a)
}
