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

// ApoyoService registra los apoyos ciudadanos "Yo también lo vi" (HU 12.1).
type ApoyoService struct {
	repo *repositories.ApoyoRepository
	log  *slog.Logger
}

func NewApoyoService(repo *repositories.ApoyoRepository, log *slog.Logger) *ApoyoService {
	return &ApoyoService{repo: repo, log: log}
}

// Apoyar agrega el apoyo de quien consulta. Es idempotente: apoyar dos veces deja un solo apoyo.
func (s *ApoyoService) Apoyar(ctx context.Context, sesion auth.Sesion, id int64) (*models.ApoyoReporte, error) {
	return s.cambiar(ctx, sesion, id, true)
}

// Retirar quita el apoyo de quien consulta. Es idempotente.
func (s *ApoyoService) Retirar(ctx context.Context, sesion auth.Sesion, id int64) (*models.ApoyoReporte, error) {
	return s.cambiar(ctx, sesion, id, false)
}

func (s *ApoyoService) cambiar(ctx context.Context, sesion auth.Sesion, id int64, apoyar bool) (*models.ApoyoReporte, error) {
	if !sesion.Rol.PuedeApoyar() { // la ruta ya lo filtra; defensa adicional
		return nil, response.Forbidden(dominio.ApoyoRolNoValido.Mensaje())
	}

	a, err := s.repo.Cambiar(ctx, id, sesion.UsuarioID, apoyar, func(idAutor int64, estado dominio.Estado) error {
		return errorApoyo(dominio.EvaluarApoyo(sesion.Rol, sesion.UsuarioID, idAutor, estado))
	})
	if errors.Is(err, repositories.ErrNoEncontrado) {
		return nil, response.NotFound(msgReporteNoEncontrado)
	}
	if err != nil {
		return nil, err
	}

	if a.Cambio {
		accion := "apoyo agregado"
		if !apoyar {
			accion = "apoyo retirado"
		}
		s.log.Info(accion, "id_reporte", id, "id_usuario", sesion.UsuarioID, "apoyos", a.Apoyos)
	}
	return a, nil
}

// errorApoyo traduce el motivo del dominio a una respuesta HTTP.
func errorApoyo(m dominio.MotivoApoyo) error {
	switch m {
	case dominio.ApoyoPermitido:
		return nil
	case dominio.ApoyoRolNoValido, dominio.ApoyoPropio:
		return response.Forbidden(m.Mensaje())
	default: // ApoyoCerrado
		return response.Conflict(m.Mensaje())
	}
}
