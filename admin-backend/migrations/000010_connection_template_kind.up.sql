-- Migration 000010 (up): tipo (kind) de la plantilla de conexión.
-- El DEFAULT rellena las plantillas existentes como 'postgres'. Sin CHECK: el
-- dominio valida los valores (igual que module_data_sources.source_type).
ALTER TABLE connection_templates
    ADD COLUMN IF NOT EXISTS kind VARCHAR(16) NOT NULL DEFAULT 'postgres';
