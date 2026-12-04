package models

// ApoyoReporte es la respuesta de POST y DELETE /api/v1/reportes/{id}/apoyo (HU 12.1).
// Solo conteos: nunca dice quiénes apoyaron.
type ApoyoReporte struct {
	IDReporte    int64 `json:"id_reporte"`
	Apoyos       int64 `json:"apoyos"`         // total de ciudadanos que lo apoyan
	ApoyadoPorMi bool  `json:"apoyado_por_mi"` // si quien consulta lo apoya
	Cambio       bool  `json:"cambio"`         // false: ya estaba así (operación idempotente)
}
