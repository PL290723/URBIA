package services

import (
	"context"
	"errors"
	"log/slog"

	"github.com/PL290723/URBIA/backend-go/internal/auth"
	"github.com/PL290723/URBIA/backend-go/internal/dominio"
	"github.com/PL290723/URBIA/backend-go/internal/models"
	"github.com/PL290723/URBIA/backend-go/internal/repositories"
	"github.com/PL290723/URBIA/backend-go/internal/response"
)

const msgSoloTusReportes = "Solo puedes eliminar tus propios reportes"

// EliminacionService elimina reportes (HU 12.2): el ciudadano los suyos, el
// administrador cualquiera. Es un borrado lógico que conserva el historial.
type EliminacionService struct {
	repo *repositories.EliminacionRepository
	log  *slog.Logger
}

func NewEliminacionService(repo *repositories.EliminacionRepository, log *slog.Logger) *EliminacionService {
	return &EliminacionService{repo: repo, log: log}
}

func (s *EliminacionService) Eliminar(ctx context.Context, sesion auth.Sesion, id int64) (*models.ReporteEliminado, error) {
	e, err := s.repo.Eliminar(ctx, id, sesion.UsuarioID, func(idAutor int64) error {
		if !dominio.PuedeEliminarReporte(sesion.Rol, sesion.UsuarioID, idAutor) {
			return response.Forbidden(msgSoloTusReportes)
		}
		return nil
	})
	if errors.Is(err, repositories.ErrNoEncontrado) {
		return nil, response.NotFound(msgReporteNoEncontrado)
	}
	if err != nil {
		return nil, err
	}
	s.log.Info("reporte eliminado", "id_reporte", id, "id_usuario", sesion.UsuarioID, "rol", sesion.Rol)
	return e, nil
}
