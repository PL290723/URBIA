package dominio

// Apoyos ciudadanos, "Yo también lo vi" (HU 12.1).
//
// Un ciudadano que encuentra un problema ya reportado por otra persona lo
// apoya en lugar de crear un duplicado. Cada apoyo:
//   - vale uno por ciudadano y reporte (no se puede inflar);
//   - suma al factor recurrencia_verificada de la prioridad;
//   - solo se admite mientras el problema sigue abierto.

// PuedeApoyar: solo los ciudadanos apoyan; un administrador no "vio" el problema en la calle.
func (r Rol) PuedeApoyar() bool { return r == RolCiudadano }

// AdmiteApoyos: un reporte resuelto ya no necesita que nadie confirme que sigue ahí.
func (e Estado) AdmiteApoyos() bool { return e != EstadoResuelto }

// MotivoApoyo explica por qué no se puede apoyar un reporte.
type MotivoApoyo string

const (
	ApoyoPermitido   MotivoApoyo = ""
	ApoyoRolNoValido MotivoApoyo = "rol"
	ApoyoPropio      MotivoApoyo = "propio"
	ApoyoCerrado     MotivoApoyo = "cerrado"
)

// EvaluarApoyo decide si el usuario puede apoyar (o retirar su apoyo de) un reporte.
// Función pura: se prueba sin base de datos.
func EvaluarApoyo(rol Rol, idUsuario, idAutor int64, estado Estado) MotivoApoyo {
	switch {
	case !rol.PuedeApoyar():
		return ApoyoRolNoValido
	case idUsuario == idAutor:
		return ApoyoPropio
	case !estado.AdmiteApoyos():
		return ApoyoCerrado
	default:
		return ApoyoPermitido
	}
}

// Mensaje es el texto que ve el ciudadano cuando no puede apoyar.
func (m MotivoApoyo) Mensaje() string {
	switch m {
	case ApoyoRolNoValido:
		return "Solo un ciudadano puede apoyar un reporte"
	case ApoyoPropio:
		return "No puedes apoyar tu propio reporte"
	case ApoyoCerrado:
		return "Este reporte ya está resuelto; no necesita más apoyos"
	default:
		return ""
	}
}
