package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PL290723/URBIA/backend-go/internal/models"
)

// EliminacionRepository hace el borrado lógico de reportes (HU 12.2).
type EliminacionRepository struct{ db *pgxpool.Pool }

func NewEliminacionRepository(db *pgxpool.Pool) *EliminacionRepository {
	return &EliminacionRepository{db: db}
}

// Eliminar, en una transacción:
//  1. bloquea el reporte (FOR UPDATE) y lee su autor; uno ya eliminado no se ve
//     (política RLS de la migración 00011) y responde ErrNoEncontrado;
//  2. llama a validar(autor): si devuelve error, no cambia nada;
//  3. marca eliminado_en y eliminado_por con fn_eliminar_reporte. Desde ese momento el reporte deja de
//     existir para la API; sus datos y su historial se conservan para auditoría.
func (r *EliminacionRepository) Eliminar(ctx context.Context, idReporte, idUsuario int64,
	validar func(idAutor int64) error) (*models.ReporteEliminado, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("iniciar transacción: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var idAutor int64
	err = tx.QueryRow(ctx,
		`SELECT id_usuario FROM reporte WHERE id_reporte = $1 FOR UPDATE`, idReporte).Scan(&idAutor)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	if err != nil {
		return nil, fmt.Errorf("bloquear reporte: %w", err)
	}
	if err := validar(idAutor); err != nil {
		return nil, err
	}

	// Marcar como eliminado solo es posible con fn_eliminar_reporte (SECURITY DEFINER):
	// la política RLS no deja que urbia_app lo haga con un UPDATE directo.
	var eliminadoEn *time.Time
	err = tx.QueryRow(ctx, `SELECT fn_eliminar_reporte($1, $2)`, idReporte, idUsuario).Scan(&eliminadoEn)
	if err != nil {
		return nil, fmt.Errorf("eliminar reporte: %w", err)
	}
	if eliminadoEn == nil {
		return nil, ErrNoEncontrado
	}

	e := &models.ReporteEliminado{IDReporte: idReporte, EliminadoEn: *eliminadoEn, EliminadoPor: idUsuario}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("confirmar eliminación: %w", err)
	}
	return e, nil
}
