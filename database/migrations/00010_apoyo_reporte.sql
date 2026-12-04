-- =====================================================================
-- URBIA · HU 12.1 · Migración 00010 — Apoyos ciudadanos ("Yo también lo vi")
-- · apoyo_reporte: un ciudadano confirma que el problema de OTRA persona
--   sigue ahí, en lugar de crear un reporte duplicado.
-- · Un apoyo por ciudadano y reporte (PK compuesta): no se puede inflar.
-- · El autor no puede apoyar su propio reporte (lo valida el backend; aquí
--   no se puede expresar con un CHECK porque el autor vive en otra tabla).
-- · Los apoyos suman al factor recurrencia_verificada de la prioridad.
-- =====================================================================

-- +goose Up
SET LOCAL search_path = urbia, public;

CREATE TABLE apoyo_reporte (
                               id_reporte BIGINT      NOT NULL,
                               id_usuario BIGINT      NOT NULL,
                               fecha      TIMESTAMPTZ NOT NULL DEFAULT now(),
                               CONSTRAINT pk_apoyo_reporte PRIMARY KEY (id_reporte, id_usuario),
                               CONSTRAINT fk_apoyo_reporte_reporte FOREIGN KEY (id_reporte)
                                   REFERENCES reporte (id_reporte) ON DELETE CASCADE,
                               CONSTRAINT fk_apoyo_reporte_usuario FOREIGN KEY (id_usuario)
                                   REFERENCES usuario (id_usuario) ON DELETE CASCADE
);

-- "¿Qué reportes apoyó este ciudadano?" (la PK ya cubre la búsqueda por reporte).
CREATE INDEX ix_apoyo_reporte_id_usuario ON apoyo_reporte (id_usuario);

-- El backend solo agrega, consulta y retira apoyos.
REVOKE UPDATE, TRUNCATE ON apoyo_reporte FROM urbia_app;

-- +goose Down
SET LOCAL search_path = urbia, public;

DROP TABLE IF EXISTS apoyo_reporte;
