package dominio

import (
	"strings"
	"testing"
)

func TestEvaluarApoyo(t *testing.T) {
	casos := []struct {
		nombre string
		rol    Rol
		yo     int64
		autor  int64
		estado Estado
		quiero MotivoApoyo
	}{
		{"ciudadano apoya reporte ajeno pendiente", RolCiudadano, 2, 1, EstadoPendiente, ApoyoPermitido},
		{"ciudadano apoya reporte ajeno en proceso", RolCiudadano, 2, 1, EstadoEnProceso, ApoyoPermitido},
		{"no se apoya el propio", RolCiudadano, 1, 1, EstadoPendiente, ApoyoPropio},
		{"no se apoya uno resuelto", RolCiudadano, 2, 1, EstadoResuelto, ApoyoCerrado},
		{"el administrador no apoya", RolAdministrador, 9, 1, EstadoPendiente, ApoyoRolNoValido},
		{"propio y resuelto: manda que es propio", RolCiudadano, 1, 1, EstadoResuelto, ApoyoPropio},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := EvaluarApoyo(c.rol, c.yo, c.autor, c.estado); got != c.quiero {
				t.Fatalf("EvaluarApoyo = %q, se esperaba %q", got, c.quiero)
			}
		})
	}
}

func TestMotivoApoyoMensaje(t *testing.T) {
	if ApoyoPermitido.Mensaje() != "" {
		t.Error("un apoyo permitido no lleva mensaje")
	}
	for _, m := range []MotivoApoyo{ApoyoRolNoValido, ApoyoPropio, ApoyoCerrado} {
		if m.Mensaje() == "" {
			t.Errorf("el motivo %q debe explicar por qué", m)
		}
	}
}

func TestRecurrenciaIncluyeApoyos(t *testing.T) {
	cfg := ConfigPrioridadPorDefecto()
	// 1 reporte cercano + 2 apoyos = 3 ciudadanos → 3/4 = 0.75
	d := DatosPrioridad{Recurrencias: entero(3), Apoyos: 2, IDsRecurrentes: []int64{41},
		RadioM: 50, VentanaDias: 30, DiasAntiguedad: 0}
	f := factorRecurrencia(cfg, d)
	if !f.Disponible || f.Valor == nil || *f.Valor != 0.75 {
		t.Fatalf("se esperaba valor 0.75: %+v", f)
	}
	if f.Detalle["ciudadanos"] != 3 || f.Detalle["reportes"] != 1 || f.Detalle["apoyos"] != 2 {
		t.Errorf("el detalle debe separar reportes y apoyos: %+v", f.Detalle)
	}
	if !strings.Contains(f.Explicacion, "2 apoyo(s)") {
		t.Errorf("la explicación debe mencionar los apoyos: %q", f.Explicacion)
	}

	// Sin apoyos la explicación no los menciona.
	d.Recurrencias, d.Apoyos = entero(1), 0
	if f := factorRecurrencia(cfg, d); strings.Contains(f.Explicacion, "apoyo") {
		t.Errorf("sin apoyos no se mencionan: %q", f.Explicacion)
	}
}
