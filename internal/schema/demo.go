package schema

import (
	"context"
	"database/sql"
)

const DemoSQL = `
CREATE TABLE customers (
    customer_id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT UNIQUE NOT NULL
);
CREATE TABLE products (
    product_id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    price_cents INTEGER NOT NULL CHECK (price_cents >= 0)
);
CREATE TABLE orders (
    order_id INTEGER PRIMARY KEY,
    customer_id INTEGER NOT NULL REFERENCES customers(customer_id),
    order_date TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE order_items (
    order_id INTEGER NOT NULL REFERENCES orders(order_id) ON DELETE CASCADE,
    product_id INTEGER NOT NULL REFERENCES products(product_id),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (order_id, product_id)
);
CREATE INDEX orders_customer_idx ON orders(customer_id);
CREATE VIEW order_summary AS
SELECT o.order_id, c.name, o.order_date
FROM orders AS o JOIN customers AS c ON c.customer_id = o.customer_id;
`

func Demo(ctx context.Context) (Database, error) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return Database{}, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err = db.ExecContext(ctx, DemoSQL); err != nil {
		return Database{}, err
	}
	return InspectSQLite(ctx, db, "demo (in memory)")
}
