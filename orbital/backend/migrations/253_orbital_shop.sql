CREATE TABLE IF NOT EXISTS orbital_products (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    currency CHAR(3) NOT NULL CHECK (currency IN ('CNY','USD')),
    cents BIGINT NOT NULL CHECK (cents BETWEEN 1 AND 100000000),
    active BOOLEAN NOT NULL DEFAULT FALSE
);

-- The upstream order owns the payment state. Snapshot the terms shown at checkout.
CREATE TABLE IF NOT EXISTS orbital_sales (
    order_id BIGINT PRIMARY KEY REFERENCES payment_orders(id),
    product_id BIGINT NOT NULL REFERENCES orbital_products(id),
    name TEXT NOT NULL,
    currency CHAR(3) NOT NULL,
    cents BIGINT NOT NULL,
    delivered_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS orbital_stock (
    id BIGSERIAL PRIMARY KEY,
    product_id BIGINT NOT NULL REFERENCES orbital_products(id),
    fingerprint TEXT NOT NULL UNIQUE,
    encrypted TEXT NOT NULL,
    order_id BIGINT UNIQUE REFERENCES orbital_sales(order_id)
);
CREATE INDEX IF NOT EXISTS orbital_stock_product ON orbital_stock(product_id, id);
