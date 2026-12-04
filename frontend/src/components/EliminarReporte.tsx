// Eliminar un reporte (HU 12.2). El ciudadano solo ve el botón en sus propios
// reportes; el administrador, en todos. La API vuelve a validar los permisos.
import { useRef } from 'react'
import { useLocation, useNavigate } from 'react-router'
import { Trash2, TriangleAlert } from 'lucide-react'
import { useEliminarReporte } from '../api/consultas'
import { mensajeError } from '../api/client'
import type { ReporteDetalle } from '../api/tipos'
import { nombreCategoria } from '../lib/catalogos'
import { Aviso, Spinner } from './ui'

export function EliminarReporte({ reporte, esAdmin }: { reporte: ReporteDetalle; esAdmin: boolean }) {
  const dialogo = useRef<HTMLDialogElement>(null)
  const navegar = useNavigate()
  const eliminar = useEliminarReporte(reporte.id_reporte)

  if (!esAdmin && !reporte.es_propio) return null

  const cerrar = () => {
    if (eliminar.isPending) return
    eliminar.reset()
    dialogo.current?.close()
  }

  const confirmar = () =>
    eliminar.mutate(undefined, {
      onSuccess: () => {
        dialogo.current?.close()
        navegar(esAdmin ? '/admin/reportes' : '/mis-reportes', {
          replace: true,
          state: { aviso: `Se eliminó el reporte con folio ${reporte.id_reporte}.` },
        })
      },
    })

  const ajeno = esAdmin && !reporte.es_propio

  return (
    <>
      <button type="button" className="btn-peligro" onClick={() => dialogo.current?.showModal()}>
        <Trash2 size={18} aria-hidden /> Eliminar reporte
      </button>

      <dialog
        ref={dialogo}
        onCancel={(e) => {
          e.preventDefault()
          cerrar()
        }}
        aria-labelledby="titulo-eliminar"
        className="m-auto w-[min(28rem,calc(100vw-2rem))] rounded-2xl border border-linea bg-white p-0 text-asfalto shadow-xl backdrop:bg-asfalto/50"
      >
        <div className="p-5 sm:p-6">
          <div className="flex items-start gap-3">
            <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-red-50 text-red-700">
              <TriangleAlert size={20} aria-hidden />
            </span>
            <div>
              <h2 id="titulo-eliminar" className="titulo text-2xl">
                ¿Eliminar este reporte?
              </h2>
              <p className="mt-2 text-sm text-gris">
                {nombreCategoria(reporte.categoria)}, folio {reporte.id_reporte}.{' '}
                {ajeno
                  ? 'El reporte es de un ciudadano: dejará de verlo en su lista y en el mapa.'
                  : 'Dejará de aparecer en tu lista y en el mapa.'}{' '}
                No se puede deshacer.
              </p>
              {reporte.apoyos > 0 && (
                <p className="mt-2 text-sm text-gris">
                  También se perderán sus {reporte.apoyos} {reporte.apoyos === 1 ? 'apoyo' : 'apoyos'} de otros vecinos.
                </p>
              )}
            </div>
          </div>

          {eliminar.isError && <p className="mt-4 text-sm text-red-700">{mensajeError(eliminar.error)}</p>}

          <div className="mt-6 flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
            <button type="button" className="btn-secundario" onClick={cerrar} disabled={eliminar.isPending}>
              Cancelar
            </button>
            <button
              type="button"
              className="btn bg-red-700 text-white hover:bg-red-800 active:bg-red-900"
              onClick={confirmar}
              disabled={eliminar.isPending}
            >
              {eliminar.isPending ? <Spinner /> : <Trash2 size={18} aria-hidden />} Sí, eliminar
            </button>
          </div>
        </div>
      </dialog>
    </>
  )
}

/** Muestra el aviso que dejó la pantalla anterior al navegar (por ejemplo, tras eliminar). */
export function AvisoDeNavegacion() {
  const aviso = (useLocation().state as { aviso?: string } | null)?.aviso
  if (!aviso) return null
  return (
    <div className="mb-4" role="status">
      <Aviso tipo="exito">{aviso}</Aviso>
    </div>
  )
}
