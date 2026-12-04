package router

import (
	"github.com/gin-gonic/gin"

	"github.com/PL290723/URBIA/backend-go/internal/handlers"
)

// Eliminar un reporte (HU 12.2): cualquier usuario autenticado llega al service,
// que permite al autor (ciudadano) sus propios reportes y al administrador cualquiera.
func registerEliminacionRoutes(rg *gin.RouterGroup, h *handlers.EliminacionHandler, requireAuth gin.HandlerFunc) {
	rg.DELETE("/reportes/:id", requireAuth, h.Eliminar)
}
