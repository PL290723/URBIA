-- =====================================================================
-- URBIA · HU 12.2 · Migración 00011 — Eliminar reportes (borrado lógico)
-- · Un reporte NO se puede borrar físicamente: historial_estado es una
--   bitácora inmutable con ON DELETE RESTRICT (migración 00009).
-- · Por eso "eliminar" marca el reporte: eliminado_en y eliminado_por.
-- · Seguridad a nivel de fila (RLS) para urbia_app (el backend): un reporte
--   eliminado deja de existir para TODAS las consultas de la API (listado,
--   detalle, fotos, mapa, estadísticas, duplicados, prioridad, apoyos…) sin
--   tener que repetir el filtro en cada una.
-- · urbia_app no puede marcar ni "des-eliminar" filas por su cuenta: solo a
--   través de fn_eliminar_reporte (SECURITY DEFINER, dueño urbia_owner).
--   El backend valida ANTES quién puede eliminar (autor o administrador).
-- · El dueño (urbia_owner) no está sujeto a RLS: auditoría y respaldos ven todo.
-- =====================================================================

-- +goose Up
SET LOCAL search_path = urbia, public;

ALTER TABLE reporte
    ADD COLUMN eliminado_en  TIMESTAMPTZ,
    ADD COLUMN eliminado_por BIGINT,
    ADD CONSTRAINT fk_reporte_eliminado_por FOREIGN KEY (eliminado_por)
        REFERENCES usuario (id_usuario) ON DELETE RESTRICT,
    ADD CONSTRAINT ck_reporte_eliminacion CHECK ((eliminado_en IS NULL) = (eliminado_por IS NULL));

ALTER TABLE reporte ENABLE ROW LEVEL SECURITY;

-- Leer: solo los vigentes.
CREATE POLICY pol_reporte_select_vigentes ON reporte
    FOR SELECT TO urbia_app
    USING (eliminado_en IS NULL);

-- Crear: un reporte no nace eliminado.
CREATE POLICY pol_reporte_insert_vigentes ON reporte
    FOR INSERT TO urbia_app
    WITH CHECK (eliminado_en IS NULL);

-- Modificar: solo los vigentes, y seguir vigentes (eliminar es fn_eliminar_reporte).
CREATE POLICY pol_reporte_update_vigentes ON reporte
    FOR UPDATE TO urbia_app
    USING (eliminado_en IS NULL)
    WITH CHECK (eliminado_en IS NULL);

-- Sin política de DELETE: urbia_app no puede borrar filas de reporte.
REVOKE DELETE ON reporte FROM urbia_app;

-- Única vía para eliminar: marca el reporte y devuelve la hora. NULL si no
-- existe o ya estaba eliminado. Corre como urbia_owner (no sujeto a RLS).
-- +goose StatementBegin
CREATE FUNCTION fn_eliminar_reporte(p_id_reporte BIGINT, p_id_usuario BIGINT)
    RETURNS TIMESTAMPTZ
    LANGUAGE plpgsql
    SECURITY DEFINER
    SET search_path = urbia, pg_temp
AS
$$
DECLARE
    v_fecha TIMESTAMPTZ;
BEGIN
    UPDATE reporte
    SET eliminado_en  = now(),
        eliminado_por = p_id_usuario
    WHERE id_reporte = p_id_reporte
      AND eliminado_en IS NULL
    RETURNING eliminado_en INTO v_fecha;
    RETURN v_fecha;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION fn_eliminar_reporte(BIGINT, BIGINT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION fn_eliminar_reporte(BIGINT, BIGINT) TO urbia_app;

-- +goose Down
SET LOCAL search_path = urbia, public;

DROP FUNCTION IF EXISTS fn_eliminar_reporte(BIGINT, BIGINT);
GRANT DELETE ON reporte TO urbia_app;
DROP POLICY IF EXISTS pol_reporte_update_vigentes ON reporte;
DROP POLICY IF EXISTS pol_reporte_insert_vigentes ON reporte;
DROP POLICY IF EXISTS pol_reporte_select_vigentes ON reporte;
ALTER TABLE reporte DISABLE ROW LEVEL SECURITY;

ALTER TABLE reporte
    DROP CONSTRAINT IF EXISTS ck_reporte_eliminacion,
    DROP CONSTRAINT IF EXISTS fk_reporte_eliminado_por,
    DROP COLUMN IF EXISTS eliminado_por,
    DROP COLUMN IF EXISTS eliminado_en;
