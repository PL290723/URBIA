# Apoyos ciudadanos: "Yo también lo vi" (HU 12.1)

Cuando varios vecinos ven el mismo bache, lo normal es que cada uno cree su propio
reporte. Con los apoyos, el segundo vecino **confirma el reporte que ya existe** en lugar
de duplicarlo:

- La administración recibe **un solo reporte** con el número de personas que lo confirman.
- Los apoyos **suben la prioridad**: cuentan en el factor `recurrencia_verificada` ([prioridad.md](prioridad.md)).
- Al crear un reporte, la app muestra los problemas abiertos cerca del punto
  ("¿Ya lo reportaron?") para apoyarlos con un toque.

## Endpoints

| Método | Ruta | Qué hace | Respuesta |
|---|---|---|---|
| `POST` | `/api/v1/reportes/{id}/apoyo` | Agrega mi apoyo | `201` si se agregó · `200` si ya lo apoyaba |
| `DELETE` | `/api/v1/reportes/{id}/apoyo` | Retira mi apoyo | `200` (aunque no lo apoyara) |

Las dos operaciones son **idempotentes**: repetirlas no suma ni resta dos veces.

```json
{ "success": true, "data": { "id_reporte": 12, "apoyos": 3, "apoyado_por_mi": true, "cambio": true } }
```

| Caso | Respuesta |
|---|---|
| Sin token | `401` |
| Administrador | `403` (el administrador no "vio" el problema en la calle) |
| El autor apoya su propio reporte | `403` |
| Reporte `resuelto` | `409 CONFLICTO` |
| Reporte inexistente | `404` |

## Lo que agregan las consultas

| Endpoint | Campo nuevo |
|---|---|
| `GET /api/v1/reportes` | `apoyos` en cada elemento |
| `GET /api/v1/reportes/{id}` | `apoyos`, `apoyado_por_mi`, `puede_apoyar` |

`puede_apoyar` es `true` solo para un ciudadano que no es el autor, con el reporte sin resolver.

## Reglas y datos personales

- Tabla `apoyo_reporte` (migración `00010`), PK `(id_reporte, id_usuario)`: **un apoyo
  por ciudadano y reporte**, garantizado por la base.
- Las respuestas solo traen **conteos**: nunca dicen quiénes apoyaron.
- Agregar o retirar un apoyo bloquea el reporte en modo compartido (`FOR SHARE`) en la
  misma transacción: no se puede apoyar un reporte mientras otro lo marca como resuelto.
- Un reporte resuelto conserva su total de apoyos, pero ya no admite cambios.
- Borrar un reporte o un usuario borra sus apoyos (`ON DELETE CASCADE`).

## Prioridad

`recurrencia_verificada` cuenta **ciudadanos distintos del autor** que confirman el problema:

1. los que tienen un reporte cercano de la misma categoría (HU 06.5), y
2. los que lo apoyaron y **no** están ya contados en el punto 1.

Así una persona que reportó cerca y además apoyó cuenta una sola vez. El detalle del
factor separa ambos números (`reportes`, `apoyos`, `ciudadanos`) y la explicación los
menciona, por ejemplo: *"1 reporte(s) de otros ciudadanos… más 2 apoyo(s) "Yo también lo vi""*.
Si llegan apoyos después de calcular, `GET /prioridad` marca el cálculo como desactualizado.

## Frontend

| Pantalla | Qué se ve |
|---|---|
| Detalle de un reporte | Tarjeta con el total; botón **Yo también lo vi** / **Retirar mi apoyo** |
| Nuevo reporte, paso 2 | "¿Ya lo reportaron?": hasta 3 problemas abiertos cerca del punto, con botón para apoyarlos |
| Mapa, Mis reportes, panel | Contador con un ojo junto al estado |
| Panel → Reportes | Columna **Apoyos** |

## Pruebas

```powershell
cd backend-go
go test ./internal/dominio/ ./internal/services/ ./internal/router/
go test -tags integracion ./internal/integracion/ -run TestApoyos -v -count=1   # con PostgreSQL
```
