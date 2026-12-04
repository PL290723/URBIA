package handlers

import (
	"github.com/gin-gonic/gin"

	"github.com/PL290723/URBIA/backend-go/internal/response"
	"github.com/PL290723/URBIA/backend-go/internal/services"
)

type EliminacionHandler struct {
	svc *services.EliminacionService
}

func NewEliminacionHandler(svc *services.EliminacionService) *EliminacionHandler {
	return &EliminacionHandler{svc: svc}
}

// Eliminar: DELETE /api/v1/reportes/:id — el autor (ciudadano) o un administrador.
func (h *EliminacionHandler) Eliminar(c *gin.Context) {
	sesion, ok := sesionRequerida(c)
	if !ok {
		return
	}
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	e, err := h.svc.Eliminar(c.Request.Context(), sesion, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, e)
}
