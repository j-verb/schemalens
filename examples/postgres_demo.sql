-- Load into a fresh disposable PostgreSQL database:
-- psql -v ON_ERROR_STOP=1 -d schemalens_demo -f examples/postgres_demo.sql
BEGIN;
CREATE SCHEMA shop;
CREATE TABLE shop.customers (
    customer_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL,
    email text UNIQUE NOT NULL
);
CREATE TABLE shop.products (
    product_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL,
    price_cents integer NOT NULL CHECK (price_cents >= 0)
);
CREATE TABLE shop.orders (
    order_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer_id bigint NOT NULL REFERENCES shop.customers(customer_id),
    order_date timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE shop.order_items (
    order_id bigint NOT NULL REFERENCES shop.orders(order_id) ON DELETE CASCADE,
    product_id bigint NOT NULL REFERENCES shop.products(product_id),
    quantity integer NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (order_id, product_id)
);
CREATE INDEX orders_customer_idx ON shop.orders(customer_id);
CREATE INDEX customers_email_lower_idx ON shop.customers(lower(email));
CREATE VIEW shop.order_summary AS
SELECT o.order_id, c.name, o.order_date
FROM shop.orders AS o JOIN shop.customers AS c USING (customer_id);
COMMIT;
