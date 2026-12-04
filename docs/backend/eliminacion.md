# Eliminar reportes (HU 12.2)

- Un **ciudadano** elimina solo **sus propios** reportes.
- Un **administrador** elimina **cualquier** reporte.

En la app aparece el botón **Eliminar reporte** en el detalle (solo a quien tiene permiso),
con una ventana de confirmación. Al terminar regresa a *Mis reportes* o a *Panel → Reportes*.

## Endpoint

`DELETE /api/v1/reportes/{id}` · cualquier usuario autenticado; el service decide.

```json
{ "success": true, "data": { "id_reporte": 12, "eliminado_en": "2026-12-04T17:00:00Z", "eliminado_por": 3 } }
```

| Caso | Respuesta |
|---|---|
| Autor (ciudadano) o administrador | `200` |
| Ciudadano con un reporte ajeno | `403` |
| No existe o ya estaba eliminado | `404` |
| Sin token | `401` |

## Por qué es un borrado lógico

`historial_estado` es una bitácora **inmutable** con `ON DELETE RESTRICT` hacia `reporte`
(migración 00009): borrar la fila rompería la trazabilidad. Por eso eliminar **marca**
el reporte (`eliminado_en`, `eliminado_por`) y conserva sus datos, fotos e historial para
auditoría.

## Cómo desaparece de la API: RLS

La migración `00011` activa **seguridad a nivel de fila** (Row Level Security) en
`reporte` para el rol `urbia_app` (el backend):

| Política | Efecto |
|---|---|
| `pol_reporte_select_vigentes` | Solo se leen reportes con `eliminado_en IS NULL` |
| `pol_reporte_insert_vigentes` | Un reporte no puede nacer eliminado |
| `pol_reporte_update_vigentes` | Solo se modifican vigentes y siguen vigentes |
| (sin política de `DELETE`) + `REVOKE DELETE` | `urbia_app` no puede borrar filas |

Así un reporte eliminado deja de existir para **todas** las consultas (listado, detalle,
mapa, fotos, historial, estadísticas, duplicados, prioridad y apoyos) sin repetir un
filtro en cada una, y ningún error de programación puede volver a mostrarlo.

La única forma de marcar un reporte es `fn_eliminar_reporte(id_reporte, id_usuario)`,
una función `SECURITY DEFINER` del dueño (`urbia_owner`) que solo puede ejecutar
`urbia_app`. El backend, en la misma transacción, bloquea el reporte (`FOR UPDATE`) y
valida **antes** quién puede eliminarlo.

`urbia_owner` no está sujeto a RLS: los respaldos y la auditoría ven todos los reportes.

```sql
-- Como urbia_owner: reportes eliminados y quién lo hizo
SELECT id_reporte, eliminado_en, eliminado_por FROM urbia.reporte WHERE eliminado_en IS NOT NULL;
```

## Pruebas

```powershell
cd backend-go
go test ./internal/dominio/ -run TestPuedeEliminarReporte
go test -tags integracion ./internal/integracion/ -run TestEliminacion -v -count=1   # con PostgreSQL
```
