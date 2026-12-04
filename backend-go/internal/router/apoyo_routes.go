package router

import (
	"github.com/gin-gonic/gin"

	"github.com/PL290723/URBIA/backend-go/internal/dominio"
	"github.com/PL290723/URBIA/backend-go/internal/handlers"
	"github.com/PL290723/URBIA/backend-go/internal/middleware"
)

// "Yo también lo vi" (HU 12.1): solo ciudadanos. Que no sea su propio reporte y
// que siga abierto lo valida el service.
func registerApoyoRoutes(rg *gin.RouterGroup, h *handlers.ApoyoHandler, requireAuth gin.HandlerFunc) {
	soloCiudadano := middleware.RequirePermiso(dominio.Rol.PuedeApoyar)
	rg.POST("/reportes/:id/apoyo", requireAuth, soloCiudadano, h.Apoyar)
	rg.DELETE("/reportes/:id/apoyo", requireAuth, soloCiudadano, h.Retirar)
}
