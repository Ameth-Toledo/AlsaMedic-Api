-- Evita avisos repetidos cuando una operación devuelve y vuelve a descontar existencia en la misma
-- transacción (por ejemplo, editar una venta): el aviso se decide contra el stock que tenía el producto
-- al EMPEZAR la transacción, no contra el de la última escritura.
CREATE OR REPLACE FUNCTION notify_product_stock() RETURNS trigger AS $$
DECLARE
    setting TEXT := 'alsamedic.stock_inicial.p' || replace(NEW.id::text, '-', '');
    initial NUMERIC;
BEGIN
    -- Se recuerda el stock con el que el producto entró a la transacción (la variable vive solo en ella).
    initial := nullif(current_setting(setting, true), '')::numeric;
    IF initial IS NULL THEN
        initial := OLD.stock;
        PERFORM set_config(setting, initial::text, true);
    END IF;

    IF NEW.stock >= OLD.stock THEN
        RETURN NEW;
    END IF;

    IF NEW.stock = 0 AND OLD.stock > 0 AND initial > 0 THEN
        INSERT INTO notifications (type, title, body, entity_type, entity_id)
        VALUES ('stock_out', 'Producto agotado',
                NEW.name || ' se agotó (0 ' || NEW.unit || ').', 'product', NEW.id);
    ELSIF NEW.stock <= NEW.minimum_stock AND OLD.stock > NEW.minimum_stock AND initial > NEW.minimum_stock THEN
        INSERT INTO notifications (type, title, body, entity_type, entity_id)
        VALUES ('stock_low', 'Stock bajo',
                NEW.name || ': quedan ' || trim_scale(NEW.stock) || ' ' || NEW.unit
                    || ' (mínimo ' || trim_scale(NEW.minimum_stock) || ').', 'product', NEW.id);
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Ahora también debe ver los aumentos (para recordar el stock inicial), así que sin la condición WHEN.
DROP TRIGGER IF EXISTS products_stock_notify ON products;
CREATE TRIGGER products_stock_notify
    AFTER UPDATE OF stock ON products
    FOR EACH ROW
    EXECUTE FUNCTION notify_product_stock();
