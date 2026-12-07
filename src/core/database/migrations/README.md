# Migraciones

La API aplica al arrancar, en orden alfabético, los `.sql` de esta carpeta que no estén en `schema_migrations`.

- `0001_init.sql` es el esquema inicial (idempotente: se puede aplicar sobre una base que ya lo tenía).
- Para cambiar el esquema **no edites** una migración ya aplicada: crea la siguiente (`0002_descripcion.sql`).
  Usa `ALTER TABLE ... ADD COLUMN IF NOT EXISTS` y similares.
- Cada archivo corre en una transacción: si falla, no se aplica nada y la API no arranca.
