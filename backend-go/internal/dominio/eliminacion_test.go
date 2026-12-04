package dominio

import "testing"

func TestPuedeEliminarReporte(t *testing.T) {
	casos := []struct {
		nombre string
		rol    Rol
		yo     int64
		autor  int64
		quiero bool
	}{
		{"ciudadano elimina el suyo", RolCiudadano, 5, 5, true},
		{"ciudadano no elimina uno ajeno", RolCiudadano, 5, 6, false},
		{"administrador elimina cualquiera", RolAdministrador, 1, 6, true},
		{"rol desconocido no elimina", Rol("otro"), 5, 5, false},
		{"usuario sin id no elimina", RolCiudadano, 0, 0, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := PuedeEliminarReporte(c.rol, c.yo, c.autor); got != c.quiero {
				t.Fatalf("PuedeEliminarReporte = %v, se esperaba %v", got, c.quiero)
			}
		})
	}
}
