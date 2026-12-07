-- Notificaciones del sistema. Se generan en la propia base (trigger) para cubrir cualquier
-- ruta que cambie existencias: ventas, compras, movimientos de inventario y eliminaciones.
CREATE TABLE IF NOT EXISTS notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type TEXT NOT NULL,
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    entity_type TEXT,
    entity_id UUID,
    pushed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS notifications_created_idx ON notifications (created_at DESC);
CREATE INDEX IF NOT EXISTS notifications_unpushed_idx ON notifications (created_at) WHERE pushed_at IS NULL;

-- Lectura por usuario: lo que uno marca como leído no se lo marca a los demás.
CREATE TABLE IF NOT EXISTS notification_reads (
    notification_id UUID NOT NULL REFERENCES notifications (id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    read_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (notification_id, user_id)
);

-- Avisa solo al cruzar el umbral (no en cada movimiento): al agotarse, o al bajar del mínimo.
CREATE OR REPLACE FUNCTION notify_product_stock() RETURNS trigger AS $$
BEGIN
    IF NEW.stock = 0 AND OLD.stock > 0 THEN
        INSERT INTO notifications (type, title, body, entity_type, entity_id)
        VALUES ('stock_out', 'Producto agotado',
                NEW.name || ' se agotó (0 ' || NEW.unit || ').', 'product', NEW.id);
    ELSIF NEW.stock <= NEW.minimum_stock AND OLD.stock > NEW.minimum_stock THEN
        INSERT INTO notifications (type, title, body, entity_type, entity_id)
        VALUES ('stock_low', 'Stock bajo',
                NEW.name || ': quedan ' || trim_scale(NEW.stock) || ' ' || NEW.unit
                    || ' (mínimo ' || trim_scale(NEW.minimum_stock) || ').', 'product', NEW.id);
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS products_stock_notify ON products;
CREATE TRIGGER products_stock_notify
    AFTER UPDATE OF stock ON products
    FOR EACH ROW WHEN (NEW.stock < OLD.stock)
    EXECUTE FUNCTION notify_product_stock();
