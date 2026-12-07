CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE IF NOT EXISTS peoples (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    document_type TEXT,
    document_number TEXT,
    birth_date DATE,
    gender TEXT,
    phone TEXT,
    address TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT peoples_document_unique UNIQUE (document_type, document_number)
);

CREATE INDEX IF NOT EXISTS peoples_name_idx ON peoples (last_name, first_name);
CREATE INDEX IF NOT EXISTS peoples_document_number_idx ON peoples (document_number);

DROP TRIGGER IF EXISTS peoples_set_updated_at ON peoples;
CREATE TRIGGER peoples_set_updated_at
BEFORE UPDATE ON peoples
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    persona_id UUID NOT NULL UNIQUE REFERENCES peoples (id) ON DELETE CASCADE,
    email TEXT NOT NULL,
    password TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS users_email_lower_idx ON users (lower(email));

DROP TRIGGER IF EXISTS users_set_updated_at ON users;
CREATE TRIGGER users_set_updated_at
BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =====================================================================
-- Módulos de negocio (derivados del frontend alsa-medic)
-- Importes en NUMERIC(14,2). Fechas de negocio en DATE.
-- Los valores de los enums coinciden con los textos que usa el frontend.
-- =====================================================================

-- ---------- Configuración del negocio (una sola fila) ----------
CREATE TABLE IF NOT EXISTS business_settings (
    id BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
    business_name TEXT NOT NULL DEFAULT '',
    slogan TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    rfc TEXT NOT NULL DEFAULT '',
    address TEXT NOT NULL DEFAULT '',
    currency TEXT NOT NULL DEFAULT 'MXN' CHECK (currency IN ('MXN', 'USD', 'EUR')),
    theme TEXT NOT NULL DEFAULT 'dark' CHECK (theme IN ('dark', 'light')),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
INSERT INTO business_settings (id, business_name, slogan)
VALUES (TRUE, 'Alsa Medic', 'Soluciones médicas confiables')
ON CONFLICT DO NOTHING;

DROP TRIGGER IF EXISTS business_settings_set_updated_at ON business_settings;
CREATE TRIGGER business_settings_set_updated_at
BEFORE UPDATE ON business_settings
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Categorías de ingresos/egresos. is_system = solo las genera el sistema.
CREATE TABLE IF NOT EXISTS transaction_categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type TEXT NOT NULL CHECK (type IN ('Ingreso', 'Egreso')),
    name TEXT NOT NULL,
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    UNIQUE (type, name)
);

INSERT INTO transaction_categories (type, name, is_system) VALUES
    ('Ingreso', 'Cobro de venta', FALSE),
    ('Ingreso', 'Anticipo', FALSE),
    ('Ingreso', 'Otros ingresos', FALSE),
    ('Ingreso', 'Crédito recibido', TRUE),
    ('Egreso', 'Pago a proveedor', FALSE),
    ('Egreso', 'Compra de inventario', FALSE),
    ('Egreso', 'Nómina', FALSE),
    ('Egreso', 'Renta', FALSE),
    ('Egreso', 'Servicios', FALSE),
    ('Egreso', 'Marketing', FALSE),
    ('Egreso', 'Logística', FALSE),
    ('Egreso', 'Otros egresos', FALSE),
    ('Egreso', 'Pago de crédito', TRUE)
ON CONFLICT DO NOTHING;

-- ---------- Folios consecutivos ----------
CREATE SEQUENCE IF NOT EXISTS clients_number_seq;
CREATE SEQUENCE IF NOT EXISTS suppliers_number_seq;
CREATE SEQUENCE IF NOT EXISTS projects_number_seq;
CREATE SEQUENCE IF NOT EXISTS products_number_seq;
CREATE SEQUENCE IF NOT EXISTS inventory_movements_number_seq;
CREATE SEQUENCE IF NOT EXISTS transactions_number_seq;
CREATE SEQUENCE IF NOT EXISTS credits_number_seq;
CREATE SEQUENCE IF NOT EXISTS sales_folio_seq;
CREATE SEQUENCE IF NOT EXISTS quotations_folio_seq;

-- ---------- Clientes y proveedores ----------
CREATE TABLE IF NOT EXISTS clients (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    number INTEGER NOT NULL UNIQUE DEFAULT nextval('clients_number_seq'),
    name TEXT NOT NULL,
    contact TEXT,
    phone TEXT,
    email TEXT,
    rfc TEXT,
    address TEXT,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS clients_name_idx ON clients (lower(name));

CREATE TABLE IF NOT EXISTS suppliers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    number INTEGER NOT NULL UNIQUE DEFAULT nextval('suppliers_number_seq'),
    code TEXT GENERATED ALWAYS AS ('PRV-' || lpad(number::text, 3, '0')) STORED,
    name TEXT NOT NULL,
    contact TEXT,
    phone TEXT,
    email TEXT,
    rfc TEXT,
    address TEXT,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS suppliers_name_idx ON suppliers (lower(name));

-- ---------- Proyectos ----------
CREATE TABLE IF NOT EXISTS projects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    number INTEGER NOT NULL UNIQUE DEFAULT nextval('projects_number_seq'),
    name TEXT NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('Productos', 'Servicios')),
    status TEXT NOT NULL DEFAULT 'Activo'
        CHECK (status IN ('Activo', 'Pausado', 'Completado', 'Cancelado')),
    client_id UUID REFERENCES clients (id) ON DELETE SET NULL,
    income_goal NUMERIC(14,2) NOT NULL DEFAULT 0 CHECK (income_goal >= 0),
    start_date DATE,
    target_date DATE,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS projects_name_lower_idx ON projects (lower(btrim(name)));
CREATE INDEX IF NOT EXISTS projects_status_idx ON projects (status);
CREATE INDEX IF NOT EXISTS projects_client_idx ON projects (client_id);

-- ---------- Inventario ----------
CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    number INTEGER NOT NULL UNIQUE DEFAULT nextval('products_number_seq'),
    name TEXT NOT NULL,
    sku TEXT,
    unit TEXT NOT NULL DEFAULT 'pza',
    stock NUMERIC(14,3) NOT NULL DEFAULT 0 CHECK (stock >= 0),
    minimum_stock NUMERIC(14,3) NOT NULL DEFAULT 0 CHECK (minimum_stock >= 0),
    cost NUMERIC(14,2) NOT NULL DEFAULT 0 CHECK (cost >= 0),
    price NUMERIC(14,2) NOT NULL DEFAULT 0 CHECK (price >= 0),
    project_id UUID REFERENCES projects (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS products_sku_idx ON products (lower(sku)) WHERE sku IS NOT NULL AND sku <> '';
CREATE INDEX IF NOT EXISTS products_project_idx ON products (project_id);

-- ---------- Cotizaciones ----------
CREATE TABLE IF NOT EXISTS quotations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    folio TEXT NOT NULL UNIQUE
        DEFAULT ('COT-' || lpad(nextval('quotations_folio_seq')::text, 2, '0')),
    date DATE NOT NULL DEFAULT CURRENT_DATE,
    client_id UUID REFERENCES clients (id) ON DELETE SET NULL,
    client_name TEXT NOT NULL,            -- se conserva para prospectos sin registrar
    validity_days INTEGER NOT NULL DEFAULT 15 CHECK (validity_days >= 0),
    iva_rate NUMERIC(5,2) NOT NULL DEFAULT 16 CHECK (iva_rate >= 0),
    status TEXT NOT NULL DEFAULT 'Borrador'
        CHECK (status IN ('Borrador', 'Enviada', 'Aceptada', 'Rechazada', 'Convertida en venta')),
    notes TEXT,
    sale_id UUID,                         -- FK agregada tras crear sales
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS quotations_status_idx ON quotations (status);

CREATE TABLE IF NOT EXISTS quotation_lines (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    quotation_id UUID NOT NULL REFERENCES quotations (id) ON DELETE CASCADE,
    position INTEGER NOT NULL DEFAULT 0,
    description TEXT NOT NULL,
    quantity NUMERIC(14,3) NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(14,2) NOT NULL CHECK (unit_price >= 0),
    product_id UUID REFERENCES products (id) ON DELETE SET NULL
);
CREATE INDEX IF NOT EXISTS quotation_lines_quotation_idx ON quotation_lines (quotation_id);

-- ---------- Ventas ----------
CREATE TABLE IF NOT EXISTS sales (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    folio TEXT NOT NULL UNIQUE
        DEFAULT ('VTA-' || lpad(nextval('sales_folio_seq')::text, 4, '0')),
    date DATE NOT NULL DEFAULT CURRENT_DATE,
    client_id UUID NOT NULL REFERENCES clients (id) ON DELETE RESTRICT,
    project_id UUID REFERENCES projects (id) ON DELETE SET NULL,
    quotation_id UUID REFERENCES quotations (id) ON DELETE SET NULL,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS sales_client_idx ON sales (client_id);
CREATE INDEX IF NOT EXISTS sales_project_idx ON sales (project_id);
CREATE INDEX IF NOT EXISTS sales_date_idx ON sales (date);

DO $$ BEGIN
    ALTER TABLE quotations
        ADD CONSTRAINT quotations_sale_fk FOREIGN KEY (sale_id) REFERENCES sales (id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL; END $$;

CREATE TABLE IF NOT EXISTS sale_concepts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sale_id UUID NOT NULL REFERENCES sales (id) ON DELETE CASCADE,
    position INTEGER NOT NULL DEFAULT 0,
    description TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('Producto', 'Servicio')),
    quantity NUMERIC(14,3) NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(14,2) NOT NULL CHECK (unit_price >= 0),
    product_id UUID REFERENCES products (id) ON DELETE SET NULL
);
CREATE INDEX IF NOT EXISTS sale_concepts_sale_idx ON sale_concepts (sale_id);

CREATE TABLE IF NOT EXISTS sale_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sale_id UUID NOT NULL REFERENCES sales (id) ON DELETE CASCADE,
    date DATE NOT NULL DEFAULT CURRENT_DATE,
    amount NUMERIC(14,2) NOT NULL CHECK (amount > 0),
    method TEXT NOT NULL
        CHECK (method IN ('Efectivo', 'Transferencia', 'Tarjeta', 'Depósito', 'Cheque', 'Otro')),
    reference TEXT,
    note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS sale_payments_sale_idx ON sale_payments (sale_id);

CREATE TABLE IF NOT EXISTS sale_credit_notes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sale_id UUID NOT NULL REFERENCES sales (id) ON DELETE CASCADE,
    date DATE NOT NULL DEFAULT CURRENT_DATE,
    amount NUMERIC(14,2) NOT NULL CHECK (amount > 0),
    reason TEXT NOT NULL CHECK (reason IN ('Descuento', 'Devolución', 'Ajuste')),
    note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS sale_credit_notes_sale_idx ON sale_credit_notes (sale_id);

-- Total, pagado y estado de cada venta se calculan, no se almacenan.
CREATE OR REPLACE VIEW sales_summary AS
SELECT
    s.id,
    s.folio,
    s.date,
    s.client_id,
    s.project_id,
    COALESCE(c.total, 0) AS total,
    COALESCE(n.credited, 0) AS credited,
    COALESCE(p.paid, 0) AS paid,
    GREATEST(COALESCE(c.total, 0) - COALESCE(n.credited, 0), 0) AS net_total,
    CASE
        WHEN COALESCE(p.paid, 0) >= GREATEST(COALESCE(c.total, 0) - COALESCE(n.credited, 0), 0) THEN 'Pagada'
        WHEN COALESCE(p.paid, 0) > 0 OR COALESCE(n.credited, 0) > 0 THEN 'Parcial'
        ELSE 'Pendiente'
    END AS status
FROM sales s
LEFT JOIN (SELECT sale_id, SUM(quantity * unit_price) AS total FROM sale_concepts GROUP BY sale_id) c ON c.sale_id = s.id
LEFT JOIN (SELECT sale_id, SUM(amount) AS credited FROM sale_credit_notes GROUP BY sale_id) n ON n.sale_id = s.id
LEFT JOIN (SELECT sale_id, SUM(amount) AS paid FROM sale_payments GROUP BY sale_id) p ON p.sale_id = s.id;

-- ---------- Compras y pagos a proveedores ----------
CREATE TABLE IF NOT EXISTS purchases (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    supplier_id UUID NOT NULL REFERENCES suppliers (id) ON DELETE RESTRICT,
    date DATE NOT NULL DEFAULT CURRENT_DATE,
    concept TEXT NOT NULL,
    subtotal NUMERIC(14,2) NOT NULL DEFAULT 0 CHECK (subtotal >= 0),
    shipping NUMERIC(14,2) NOT NULL DEFAULT 0 CHECK (shipping >= 0),
    tax NUMERIC(14,2) NOT NULL DEFAULT 0 CHECK (tax >= 0),          -- IVA
    iva_withheld NUMERIC(14,2) NOT NULL DEFAULT 0 CHECK (iva_withheld >= 0),
    isr_withheld NUMERIC(14,2) NOT NULL DEFAULT 0 CHECK (isr_withheld >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS purchases_supplier_idx ON purchases (supplier_id);
CREATE INDEX IF NOT EXISTS purchases_date_idx ON purchases (date);

-- Productos recibidos por una compra (entradas de inventario).
CREATE TABLE IF NOT EXISTS purchase_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    purchase_id UUID NOT NULL REFERENCES purchases (id) ON DELETE CASCADE,
    product_id UUID NOT NULL REFERENCES products (id) ON DELETE RESTRICT,
    quantity NUMERIC(14,3) NOT NULL CHECK (quantity > 0),
    detail TEXT
);
CREATE INDEX IF NOT EXISTS purchase_items_purchase_idx ON purchase_items (purchase_id);

-- ---------- Créditos (pasivos) ----------
CREATE TABLE IF NOT EXISTS credits (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    number INTEGER NOT NULL UNIQUE DEFAULT nextval('credits_number_seq'),
    folio TEXT GENERATED ALWAYS AS ('CRED-' || lpad(number::text, 3, '0')) STORED UNIQUE,
    creditor TEXT NOT NULL,
    calculation_method TEXT NOT NULL CHECK (calculation_method IN ('rate', 'fixed')),
    amount NUMERIC(14,2) NOT NULL CHECK (amount > 0),
    annual_rate NUMERIC(7,4) NOT NULL DEFAULT 0 CHECK (annual_rate >= 0),
    term_months INTEGER NOT NULL CHECK (term_months > 0),
    installment NUMERIC(14,2) NOT NULL CHECK (installment >= 0),
    total_to_pay NUMERIC(14,2) NOT NULL CHECK (total_to_pay >= 0),
    total_interest NUMERIC(14,2) NOT NULL DEFAULT 0 CHECK (total_interest >= 0),
    date DATE NOT NULL DEFAULT CURRENT_DATE,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS credit_installments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    credit_id UUID NOT NULL REFERENCES credits (id) ON DELETE CASCADE,
    number INTEGER NOT NULL CHECK (number > 0),
    due_date DATE NOT NULL,
    amount NUMERIC(14,2) NOT NULL,
    principal NUMERIC(14,2) NOT NULL,
    interest NUMERIC(14,2) NOT NULL,
    balance NUMERIC(14,2) NOT NULL,
    UNIQUE (credit_id, number)
);

CREATE TABLE IF NOT EXISTS credit_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    credit_id UUID NOT NULL REFERENCES credits (id) ON DELETE CASCADE,
    date DATE NOT NULL DEFAULT CURRENT_DATE,
    amount NUMERIC(14,2) NOT NULL CHECK (amount > 0),
    principal NUMERIC(14,2) NOT NULL CHECK (principal >= 0),
    interest NUMERIC(14,2) NOT NULL CHECK (interest >= 0),
    method TEXT NOT NULL CHECK (method IN ('Transferencia', 'Efectivo', 'Tarjeta', 'Cheque')),
    note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT credit_payments_split_ck CHECK (principal + interest = amount)
);
CREATE INDEX IF NOT EXISTS credit_payments_credit_idx ON credit_payments (credit_id);

-- ---------- Libro de ingresos y egresos ----------
-- Los movimientos generados por otros módulos (cobros, pagos a proveedor,
-- créditos) se marcan automatic = TRUE y apuntan a su origen.
CREATE TABLE IF NOT EXISTS supplier_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    supplier_id UUID NOT NULL REFERENCES suppliers (id) ON DELETE RESTRICT,
    date DATE NOT NULL DEFAULT CURRENT_DATE,
    amount NUMERIC(14,2) NOT NULL CHECK (amount > 0),
    method TEXT NOT NULL CHECK (method IN ('Transferencia', 'Efectivo', 'Tarjeta', 'Cheque')),
    reference TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS supplier_payments_supplier_idx ON supplier_payments (supplier_id);

CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    number INTEGER NOT NULL UNIQUE DEFAULT nextval('transactions_number_seq'),
    code TEXT,                                   -- folio propio fuera del consecutivo MOV- (ABO- en cobros de venta)
    date DATE NOT NULL DEFAULT CURRENT_DATE,
    type TEXT NOT NULL CHECK (type IN ('Ingreso', 'Egreso')),
    amount NUMERIC(14,2) NOT NULL CHECK (amount > 0),
    category TEXT NOT NULL,
    concept TEXT NOT NULL,
    automatic BOOLEAN NOT NULL DEFAULT FALSE,
    project_id UUID REFERENCES projects (id) ON DELETE SET NULL,
    sale_payment_id UUID UNIQUE REFERENCES sale_payments (id) ON DELETE CASCADE,
    supplier_payment_id UUID UNIQUE REFERENCES supplier_payments (id) ON DELETE CASCADE,
    credit_id UUID REFERENCES credits (id) ON DELETE CASCADE,          -- crédito recibido
    credit_payment_id UUID UNIQUE REFERENCES credit_payments (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE OR REPLACE FUNCTION transactions_set_code()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.code IS NULL AND NEW.sale_payment_id IS NOT NULL THEN
        NEW.code = 'ABO-' || lpad(NEW.number::text, 4, '0');
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS transactions_set_code_trg ON transactions;
CREATE TRIGGER transactions_set_code_trg
BEFORE INSERT ON transactions
FOR EACH ROW EXECUTE FUNCTION transactions_set_code();

CREATE INDEX IF NOT EXISTS transactions_date_idx ON transactions (date);
CREATE INDEX IF NOT EXISTS transactions_type_idx ON transactions (type);
CREATE INDEX IF NOT EXISTS transactions_project_idx ON transactions (project_id);

-- ---------- Movimientos de inventario ----------
CREATE TABLE IF NOT EXISTS inventory_movements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    number INTEGER NOT NULL UNIQUE DEFAULT nextval('inventory_movements_number_seq'),
    product_id UUID NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    date DATE NOT NULL DEFAULT CURRENT_DATE,
    type TEXT NOT NULL CHECK (type IN ('Entrada', 'Salida')),
    quantity NUMERIC(14,3) NOT NULL CHECK (quantity > 0),
    note TEXT,
    sale_id UUID REFERENCES sales (id) ON DELETE SET NULL,
    purchase_id UUID REFERENCES purchases (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS inventory_movements_product_idx ON inventory_movements (product_id, date);

-- ---------- Impuestos: IVA y retenciones por compra ----------
CREATE OR REPLACE VIEW tax_purchases AS
SELECT
    p.id,
    p.date,
    s.name AS supplier_name,
    p.concept,
    p.subtotal,
    p.shipping,
    p.tax AS iva,
    p.iva_withheld,
    p.isr_withheld,
    p.subtotal + p.shipping + p.tax - p.iva_withheld - p.isr_withheld AS total
FROM purchases p
JOIN suppliers s ON s.id = p.supplier_id;

-- ---------- Triggers updated_at ----------
DO $$
DECLARE t TEXT;
BEGIN
    FOREACH t IN ARRAY ARRAY['clients','suppliers','projects','products','quotations','sales','credits','transactions']
    LOOP
        EXECUTE format('DROP TRIGGER IF EXISTS %I_set_updated_at ON %I', t, t);
        EXECUTE format('CREATE TRIGGER %I_set_updated_at BEFORE UPDATE ON %I FOR EACH ROW EXECUTE FUNCTION set_updated_at()', t, t);
    END LOOP;
END $$;

-- ---------- Vistas con la forma que espera el frontend ----------
-- Folio visible del movimiento: el propio (ABO-...) o el consecutivo MOV-.
CREATE OR REPLACE VIEW transactions_ledger AS
SELECT
    t.*,
    COALESCE(t.code, 'MOV-' || lpad(t.number::text, 4, '0')) AS folio,
    sp.sale_id,
    s.folio AS sale_folio,
    pr.name AS project_name
FROM transactions t
LEFT JOIN sale_payments sp ON sp.id = t.sale_payment_id
LEFT JOIN sales s ON s.id = sp.sale_id
LEFT JOIN projects pr ON pr.id = t.project_id;

-- CreditMovement del frontend: ingresos/egresos ligados a un crédito.
CREATE OR REPLACE VIEW credit_movements AS
SELECT
    t.id,
    t.number,
    COALESCE(t.code, 'MOV-' || lpad(t.number::text, 4, '0')) AS folio,
    c.id AS credit_id,
    c.folio AS credit_folio,
    t.type,
    t.category,
    t.date,
    t.amount,
    t.concept,
    t.credit_payment_id AS payment_id
FROM transactions t
LEFT JOIN credit_payments cp ON cp.id = t.credit_payment_id
JOIN credits c ON c.id = COALESCE(t.credit_id, cp.credit_id);

-- SaleIncomeMovement del frontend: abonos de venta en el libro.
CREATE OR REPLACE VIEW sale_income_movements AS
SELECT
    t.id,
    t.code AS folio,
    t.number,
    s.folio AS sale_folio,
    t.date,
    t.amount,
    t.concept,
    pr.name AS project
FROM transactions t
JOIN sale_payments sp ON sp.id = t.sale_payment_id
JOIN sales s ON s.id = sp.sale_id
LEFT JOIN projects pr ON pr.id = s.project_id;
