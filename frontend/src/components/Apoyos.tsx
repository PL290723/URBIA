// "Yo también lo vi" (HU 12.1): un ciudadano confirma el problema de otra persona
// en lugar de crear un reporte duplicado. Los apoyos suben la prioridad del reporte.
import { useMemo } from 'react'
import { Link } from 'react-router'
import { Check, Eye, EyeOff, Users } from 'lucide-react'
import { useApoyo, useReportes } from '../api/consultas'
import { mensajeError } from '../api/client'
import type { ReporteDetalle, ReporteResumen } from '../api/tipos'
import { ESTADO_INFO, nombreCategoria } from '../lib/catalogos'
import { haceCuanto } from '../lib/formato'
import { IconoCategoria, Spinner } from './ui'

/** "1 vecino" / "3 vecinos". */
function vecinos(n: number): string {
  return `${n} ${n === 1 ? 'vecino' : 'vecinos'}`
}

/** Pastilla compacta para listas y ventanas del mapa. No se muestra con 0. */
export function ContadorApoyos({ apoyos, className = '' }: { apoyos: number | undefined; className?: string }) {
  if (!apoyos) return null
  return (
    <span
      className={`inline-flex items-center gap-1 rounded-full bg-urbia-50 px-2 py-0.5 text-xs font-semibold text-urbia-800 tabular-nums ${className}`}
      title={`${vecinos(apoyos)} también lo vieron`}
    >
      <Eye size={13} strokeWidth={2.25} aria-hidden />
      {apoyos}
      <span className="sr-only">{apoyos === 1 ? 'apoyo' : 'apoyos'}</span>
    </span>
  )
}

/** Tarjeta del detalle: total de apoyos y, para un ciudadano ajeno, el botón. */
export function TarjetaApoyos({ reporte }: { reporte: ReporteDetalle }) {
  const apoyo = useApoyo(reporte.id_reporte)
  // Una API anterior a la HU 12.1 no manda estos campos: mejor no mostrar nada que mostrar "undefined"
  if (typeof reporte.apoyos !== 'number') return null
  const apoyos = Math.max(0, reporte.apoyos)
  const mio = reporte.apoyado_por_mi === true
  const puede = reporte.puede_apoyar === true

  // El autor y el administrador solo ven el total, y solo si hay algo que ver
  if (!puede && !mio && apoyos === 0) return null

  const otros = Math.max(0, apoyos - 1)
  let texto: string
  if (reporte.es_propio)
    texto = apoyos === 1 ? 'Un vecino confirmó que también ve este problema.' : `${vecinos(apoyos)} confirmaron que también ven este problema.`
  else if (mio && otros === 0) texto = 'Confirmaste que este problema sigue ahí. ¡Gracias!'
  else if (mio) texto = `Tú y ${vecinos(otros)} más confirmaron que sigue ahí.`
  else if (apoyos === 1) texto = 'Un vecino también lo vio. ¿Tú también?'
  else if (apoyos > 1) texto = `${vecinos(apoyos)} también lo vieron. ¿Tú también?`
  else if (puede) texto = 'Si también lo viste, confírmalo aquí en vez de crear otro reporte.'
  else texto = `${vecinos(apoyos)} lo apoyaron.`

  return (
    <section className="hoja flex flex-wrap items-center gap-4 p-4" aria-live="polite">
      <div className="flex items-center gap-3">
        <span className="flex size-12 shrink-0 items-center justify-center rounded-full bg-urbia-50 text-urbia-800">
          <Users size={22} aria-hidden />
        </span>
        <div>
          <p key={apoyos} className="titulo latido text-3xl text-urbia-900 tabular-nums">
            {apoyos}
          </p>
          <p className="text-xs font-medium tracking-wide text-gris uppercase">{apoyos === 1 ? 'apoyo' : 'apoyos'}</p>
        </div>
      </div>

      <p className="min-w-40 flex-1 text-sm text-asfalto">{texto}</p>

      {puede && (
        <div className="w-full sm:w-auto">
          <button
            type="button"
            className={`${mio ? 'btn-secundario' : 'btn-primario'} w-full sm:w-auto`}
            disabled={apoyo.isPending}
            aria-pressed={mio}
            onClick={() => apoyo.mutate(!mio)}
          >
            {apoyo.isPending ? <Spinner /> : mio ? <EyeOff size={18} aria-hidden /> : <Eye size={18} aria-hidden />}
            {mio ? 'Retirar mi apoyo' : 'Yo también lo vi'}
          </button>
          {apoyo.isError && <p className="mt-1.5 text-sm text-red-700">{mensajeError(apoyo.error)}</p>}
        </div>
      )}
    </section>
  )
}

// ------------------------------------------------------------------------
// "¿Ya lo reportaron?": al crear un reporte se buscan problemas abiertos cerca
// del punto para que el ciudadano los apoye en vez de duplicarlos.
// ------------------------------------------------------------------------

/** ~70 m alrededor del punto; la API lo agranda a su cuadrícula pública (~110 m). */
const MARGEN_GRADOS = 0.0006
const ABIERTOS = 'pendiente,en_revision,en_proceso'
const MAXIMO_SUGERENCIAS = 3

function FilaParecido({ r }: { r: ReporteResumen }) {
  const apoyo = useApoyo(r.id_reporte)
  const hecho = apoyo.isSuccess && apoyo.data.apoyado_por_mi
  const total = apoyo.data?.apoyos ?? r.apoyos

  return (
    <li className="flex gap-3 py-3">
      <IconoCategoria categoria={r.categoria} tamano="sm" />
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
          <span className="font-semibold">{nombreCategoria(r.categoria)}</span>
          <span className="text-xs font-medium" style={{ color: ESTADO_INFO[r.estado].color }}>
            {ESTADO_INFO[r.estado].etiqueta}
          </span>
          <ContadorApoyos apoyos={total} />
          <span className="text-xs text-gris-claro">{haceCuanto(r.fecha_creacion)}</span>
        </div>
        <p className="mt-0.5 line-clamp-2 text-sm text-gris">{r.descripcion}</p>
        <div className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-2">
          {hecho ? (
            <span className="inline-flex items-center gap-1.5 text-sm font-semibold text-urbia-800">
              <Check size={16} strokeWidth={3} aria-hidden /> Sumaste tu apoyo
            </span>
          ) : (
            <button type="button" className="btn-primario px-3 py-1.5 text-sm" disabled={apoyo.isPending} onClick={() => apoyo.mutate(true)}>
              {apoyo.isPending ? <Spinner /> : <Eye size={16} aria-hidden />} Yo también lo vi
            </button>
          )}
          <Link to={`/reportes/${r.id_reporte}`} className="btn-texto text-sm">
            Ver reporte
          </Link>
        </div>
        {apoyo.isError && <p className="mt-1.5 text-sm text-red-700">{mensajeError(apoyo.error)}</p>}
      </div>
    </li>
  )
}

/** Lista de reportes abiertos de otras personas cerca del punto elegido. */
export function ReportesParecidos({ punto }: { punto: [number, number] | null }) {
  // Redondeado a ~10 m para no consultar con cada pequeña mejora del GPS
  const bbox = useMemo(() => {
    if (!punto) return undefined
    const [lat, lon] = punto.map((n) => Math.round(n * 10000) / 10000)
    const r = (n: number) => n.toFixed(5)
    return `${r(lon - MARGEN_GRADOS)},${r(lat - MARGEN_GRADOS)},${r(lon + MARGEN_GRADOS)},${r(lat + MARGEN_GRADOS)}`
  }, [punto])

  const { data } = useReportes({ bbox, estado: ABIERTOS, por_pagina: 20 }, !!bbox)

  const parecidos = useMemo(() => {
    if (!data || !punto) return []
    const d = (x: ReporteResumen) => (x.ubicacion.latitud - punto[0]) ** 2 + (x.ubicacion.longitud - punto[1]) ** 2
    return data.elementos
      .filter((x) => !x.es_propio)
      .sort((a, b) => (b.apoyos ?? 0) - (a.apoyos ?? 0) || d(a) - d(b))
      .slice(0, MAXIMO_SUGERENCIAS)
  }, [data, punto])

  if (parecidos.length === 0) return null

  return (
    <section className="mt-4 rounded-2xl border-2 border-urbia-200 bg-urbia-50 p-4" aria-live="polite">
      <div className="flex items-start gap-3">
        <Users size={22} className="mt-0.5 shrink-0 text-urbia-700" aria-hidden />
        <div>
          <h3 className="font-semibold text-urbia-900">¿Ya lo reportaron?</h3>
          <p className="text-sm text-urbia-900">
            {parecidos.length === 1 ? 'Hay un problema abierto' : `Hay ${parecidos.length} problemas abiertos`} cerca de este punto. Si es el
            mismo, apóyalo: sube su prioridad sin crear un reporte repetido.
          </p>
        </div>
      </div>
      <ul className="mt-2 divide-y divide-urbia-200">
        {parecidos.map((r) => (
          <FilaParecido key={r.id_reporte} r={r} />
        ))}
      </ul>
      <p className="mt-1 text-xs text-gris">¿Es otro problema? Continúa con tu reporte.</p>
    </section>
  )
}
