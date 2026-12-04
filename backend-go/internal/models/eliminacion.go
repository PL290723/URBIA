package models

import "time"

// ReporteEliminado es la respuesta de DELETE /api/v1/reportes/{id} (HU 12.2).
type ReporteEliminado struct {
	IDReporte    int64     `json:"id_reporte"`
	EliminadoEn  time.Time `json:"eliminado_en"`
	EliminadoPor int64     `json:"eliminado_por"`
}
