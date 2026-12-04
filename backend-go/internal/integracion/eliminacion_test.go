//go:build integracion

package integracion

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"
	"testing"
	"time"
)

// HU 12.2 — Eliminar reportes (borrado lógico con RLS) con PostgreSQL real.
func TestEliminacion_Reportes(t *testing.T) {
	api := nuevaAPI(t, opcionesAPI{})
	autor := registrarUsuario(t, api, "Autor 12.2")
	otro := registrarUsuario(t, api, "Vecino 12.2")
	admin := registrarAdministrador(t, api)

	crear := func(u usuarioPrueba) (int64, int64) {
		t.Helper()
		r := crearReporteCon(t, api, u.token, fotoSintetica(t), map[string]string{
			"descripcion":      fmt.Sprintf("[IT 12.2] Basura en la banqueta %d", time.Now().UnixNano()),
			"latitud":          formatoCoord(20.50 + rand.Float64()*0.05),
			"longitud":         formatoCoord(-100.85 + rand.Float64()*0.05),
			"origen_ubicacion": "manual",
		})
		r.exigir(t, http.StatusCreated) // con RLS activo se sigue pudiendo crear
		return r.entero(t, "data.id_reporte"), r.entero(t, "data.foto.id_archivo")
	}
	idPropio, idFoto := crear(autor)
	idAjeno, _ := crear(otro)

	t.Run("un ciudadano no elimina reportes ajenos", func(t *testing.T) {
		hacerJSON(t, api, http.MethodDelete, fmt.Sprintf("/api/v1/reportes/%d", idAjeno), autor.token, "").
			exigir(t, http.StatusForbidden)
		get(t, api, fmt.Sprintf("/api/v1/reportes/%d", idAjeno), otro.token).exigir(t, http.StatusOK)
		hacerJSON(t, api, http.MethodDelete, fmt.Sprintf("/api/v1/reportes/%d", idAjeno), "", "").
			exigir(t, http.StatusUnauthorized)
	})

	t.Run("el autor elimina el suyo y desaparece de la API", func(t *testing.T) {
		ruta := fmt.Sprintf("/api/v1/reportes/%d", idPropio)
		e := hacerJSON(t, api, http.MethodDelete, ruta, autor.token, "")
		e.exigir(t, http.StatusOK)
		if e.entero(t, "data.id_reporte") != idPropio || e.entero(t, "data.eliminado_por") != autor.id {
			t.Fatalf("respuesta inesperada: %s", e.crudo)
		}

		get(t, api, ruta, autor.token).exigir(t, http.StatusNotFound)
		get(t, api, ruta, admin.token).exigir(t, http.StatusNotFound)
		get(t, api, ruta+"/historial", autor.token).exigir(t, http.StatusNotFound)
		get(t, api, fmt.Sprintf("/api/v1/archivos/%d", idFoto), autor.token).exigir(t, http.StatusNotFound)
		hacerJSON(t, api, http.MethodPost, ruta+"/apoyo", otro.token, "").exigir(t, http.StatusNotFound)
		hacerJSON(t, api, http.MethodDelete, ruta, autor.token, "").exigir(t, http.StatusNotFound) // ya no existe

		if fila := buscarEnListado(t, get(t, api, "/api/v1/reportes?mios=true&por_pagina=100", autor.token), idPropio); fila != nil {
			t.Errorf("el listado aún muestra el reporte eliminado: %v", fila)
		}
	})

	t.Run("los datos se conservan para auditoría", func(t *testing.T) {
		// El pool de pruebas es urbia_app: con RLS tampoco lo ve.
		var n int
		if err := pool.QueryRow(context.Background(),
			`SELECT count(*) FROM reporte WHERE id_reporte = $1`, idPropio).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("urbia_app no debe ver reportes eliminados (RLS): count = %d", n)
		}
		if _, err := pool.Exec(context.Background(), `DELETE FROM reporte WHERE id_reporte = $1`, idAjeno); err == nil {
			t.Error("urbia_app no debe poder borrar filas de reporte")
		}
	})

	t.Run("el administrador elimina cualquiera", func(t *testing.T) {
		ruta := fmt.Sprintf("/api/v1/reportes/%d", idAjeno)
		hacerJSON(t, api, http.MethodDelete, ruta, admin.token, "").exigir(t, http.StatusOK)
		get(t, api, ruta, otro.token).exigir(t, http.StatusNotFound)
	})
}
