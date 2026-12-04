package dominio

// Eliminar reportes (HU 12.2).
//
// El borrado es LÓGICO: historial_estado es una bitácora inmutable que impide
// borrar la fila (migración 00009). Un reporte eliminado desaparece de la API
// por la política RLS de la migración 00011.

// PuedeEliminarCualquierReporte: el administrador elimina reportes de cualquiera;
// el ciudadano, solo los suyos.
func (r Rol) PuedeEliminarCualquierReporte() bool { return r == RolAdministrador }

// PuedeEliminarReporte decide si el usuario puede eliminar el reporte de idAutor.
// Función pura: se prueba sin base de datos.
func PuedeEliminarReporte(rol Rol, idUsuario, idAutor int64) bool {
	if rol.PuedeEliminarCualquierReporte() {
		return true
	}
	return rol == RolCiudadano && idUsuario > 0 && idUsuario == idAutor
}
