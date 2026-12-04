package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PL290723/URBIA/backend-go/internal/dominio"
	"github.com/PL290723/URBIA/backend-go/internal/models"
)

// ApoyoRepository guarda los apoyos ciudadanos "Yo también lo vi" (HU 12.1).
type ApoyoRepository struct{ db *pgxpool.Pool }

func NewApoyoRepository(db *pgxpool.Pool) *ApoyoRepository {
	return &ApoyoRepository{db: db}
}

// Cambiar agrega (apoyar=true) o retira (apoyar=false) el apoyo de idUsuario, en
// una transacción:
//  1. bloquea el reporte en modo compartido (FOR SHARE) y lee su autor y estado:
//     así nadie lo resuelve a la mitad (el cambio de estado usa FOR UPDATE);
//  2. llama a validar(autor, estado): si devuelve error, no cambia nada;
//  3. inserta o borra el apoyo; ambas operaciones son idempotentes;
//  4. devuelve el total actualizado.
func (r *ApoyoRepository) Cambiar(ctx context.Context, idReporte, idUsuario int64, apoyar bool,
	validar func(idAutor int64, estado dominio.Estado) error) (*models.ApoyoReporte, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("iniciar transacción: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var idAutor int64
	var estado string
	err = tx.QueryRow(ctx,
		`SELECT id_usuario, estado::text FROM reporte WHERE id_reporte = $1 FOR SHARE`, idReporte).
		Scan(&idAutor, &estado)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	if err != nil {
		return nil, fmt.Errorf("leer reporte: %w", err)
	}
	if err := validar(idAutor, dominio.Estado(estado)); err != nil {
		return nil, err
	}

	sql := `INSERT INTO apoyo_reporte (id_reporte, id_usuario) VALUES ($1, $2) ON CONFLICT DO NOTHING`
	if !apoyar {
		sql = `DELETE FROM apoyo_reporte WHERE id_reporte = $1 AND id_usuario = $2`
	}
	tag, err := tx.Exec(ctx, sql, idReporte, idUsuario)
	if err != nil {
		return nil, fmt.Errorf("guardar apoyo: %w", err)
	}

	a := &models.ApoyoReporte{IDReporte: idReporte, ApoyadoPorMi: apoyar, Cambio: tag.RowsAffected() > 0}
	if a.Apoyos, err = contarApoyos(ctx, tx, idReporte); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("confirmar apoyo: %w", err)
	}
	return a, nil
}

// ApoyadoPor indica si idUsuario apoya el reporte.
func (r *ApoyoRepository) ApoyadoPor(ctx context.Context, idReporte, idUsuario int64) (bool, error) {
	var existe bool
	err := r.db.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM apoyo_reporte WHERE id_reporte = $1 AND id_usuario = $2)`,
		idReporte, idUsuario).Scan(&existe)
	if err != nil {
		return false, fmt.Errorf("leer apoyo: %w", err)
	}
	return existe, nil
}

func contarApoyos(ctx context.Context, db ejecutor, idReporte int64) (int64, error) {
	var n int64
	if err := db.QueryRow(ctx,
		`SELECT count(*) FROM apoyo_reporte WHERE id_reporte = $1`, idReporte).Scan(&n); err != nil {
		return 0, fmt.Errorf("contar apoyos: %w", err)
	}
	return n, nil
}
