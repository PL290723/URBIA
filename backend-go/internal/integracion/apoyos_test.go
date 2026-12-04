//go:build integracion

package integracion

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"testing"
	"time"
)

// HU 12.1 — "Yo también lo vi": apoyos ciudadanos con PostgreSQL real.
// No necesita a Python (la IA queda apagada).
func TestApoyos_YoTambienLoVi(t *testing.T) {
	api := nuevaAPI(t, opcionesAPI{})
	autor := registrarUsuario(t, api, "Autor 12.1")
	vecino := registrarUsuario(t, api, "Vecino 12.1")
	otroVecino := registrarUsuario(t, api, "Otro vecino 12.1")
	admin := registrarAdministrador(t, api)

	lat := 20.50 + rand.Float64()*0.05
	lon := -100.85 + rand.Float64()*0.05
	r := crearReporteCon(t, api, autor.token, fotoSintetica(t), map[string]string{
		"descripcion":      fmt.Sprintf("[IT 12.1] Bache en la esquina %d", time.Now().UnixNano()),
		"latitud":          formatoCoord(lat),
		"longitud":         formatoCoord(lon),
		"origen_ubicacion": "manual",
	})
	r.exigir(t, http.StatusCreated)
	id := r.entero(t, "data.id_reporte")
	ruta := fmt.Sprintf("/api/v1/reportes/%d/apoyo", id)
	detalle := fmt.Sprintf("/api/v1/reportes/%d", id)

	t.Run("el detalle nace sin apoyos", func(t *testing.T) {
		d := get(t, api, detalle, vecino.token)
		d.exigir(t, http.StatusOK)
		if d.entero(t, "data.apoyos") != 0 || d.valor("data.apoyado_por_mi") != false || d.valor("data.puede_apoyar") != true {
			t.Fatalf("detalle inicial inesperado: %s", d.crudo)
		}
		if a := get(t, api, detalle, autor.token); a.valor("data.puede_apoyar") != false {
			t.Errorf("el autor no puede apoyar su propio reporte: %s", a.crudo)
		}
	})

	t.Run("apoyar es idempotente", func(t *testing.T) {
		p := hacerJSON(t, api, http.MethodPost, ruta, vecino.token, "")
		p.exigir(t, http.StatusCreated)
		if p.entero(t, "data.apoyos") != 1 || p.valor("data.cambio") != true {
			t.Fatalf("primer apoyo: %s", p.crudo)
		}
		otra := hacerJSON(t, api, http.MethodPost, ruta, vecino.token, "")
		otra.exigir(t, http.StatusOK)
		if otra.entero(t, "data.apoyos") != 1 || otra.valor("data.cambio") != false {
			t.Fatalf("repetir no debe sumar: %s", otra.crudo)
		}
		hacerJSON(t, api, http.MethodPost, ruta, otroVecino.token, "").exigir(t, http.StatusCreated)

		d := get(t, api, detalle, vecino.token)
		if d.entero(t, "data.apoyos") != 2 || d.valor("data.apoyado_por_mi") != true {
			t.Errorf("el detalle debe mostrar 2 apoyos y el mío: %s", d.crudo)
		}
		l := get(t, api, "/api/v1/reportes?mios=true", autor.token)
		if fila := buscarEnListado(t, l, id); fila["apoyos"] != float64(2) {
			t.Errorf("el listado debe traer apoyos=2: %v", fila)
		}
	})

	t.Run("permisos", func(t *testing.T) {
		hacerJSON(t, api, http.MethodPost, ruta, autor.token, "").exigir(t, http.StatusForbidden)
		hacerJSON(t, api, http.MethodPost, ruta, admin.token, "").exigir(t, http.StatusForbidden)
		hacerJSON(t, api, http.MethodPost, ruta, "", "").exigir(t, http.StatusUnauthorized)
		hacerJSON(t, api, http.MethodPost, "/api/v1/reportes/999999999/apoyo", vecino.token, "").
			exigir(t, http.StatusNotFound)
	})

	t.Run("retirar el apoyo", func(t *testing.T) {
		q := hacerJSON(t, api, http.MethodDelete, ruta, otroVecino.token, "")
		q.exigir(t, http.StatusOK)
		if q.entero(t, "data.apoyos") != 1 || q.valor("data.apoyado_por_mi") != false {
			t.Fatalf("retirar: %s", q.crudo)
		}
		hacerJSON(t, api, http.MethodDelete, ruta, otroVecino.token, "").exigir(t, http.StatusOK) // idempotente
	})

	t.Run("un reporte resuelto ya no admite apoyos", func(t *testing.T) {
		estado := fmt.Sprintf("/api/v1/reportes/%d/estado", id)
		for _, e := range []string{"en_revision", "en_proceso", "resuelto"} {
			hacerJSON(t, api, http.MethodPatch, estado, admin.token, fmt.Sprintf(`{"estado":%q}`, e)).
				exigir(t, http.StatusOK)
		}
		hacerJSON(t, api, http.MethodPost, ruta, otroVecino.token, "").exigir(t, http.StatusConflict)
		if d := get(t, api, detalle, otroVecino.token); d.valor("data.puede_apoyar") != false || d.entero(t, "data.apoyos") != 1 {
			t.Errorf("resuelto: conserva el total y ya no se puede apoyar: %s", d.crudo)
		}
	})
}
