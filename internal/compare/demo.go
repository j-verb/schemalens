package compare

import (
	"context"
	"database/sql"

	"github.com/j-verb/schemalens/internal/schema"
)

func Demo(ctx context.Context) (schema.Database, schema.Database, error) {
	before, err := schema.Demo(ctx)
	if err != nil {
		return before, schema.Database{}, err
	}
	before.Name = "demo before"
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return before, schema.Database{}, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.ExecContext(ctx, schema.DemoSQL+`
ALTER TABLE customers ADD COLUMN phone TEXT;
DROP INDEX orders_customer_idx;
CREATE INDEX orders_by_customer_date ON orders(customer_id,order_date);
CREATE TABLE shipments (shipment_id INTEGER PRIMARY KEY, order_id INTEGER NOT NULL REFERENCES orders(order_id));
DROP VIEW order_summary;
`)
	if err != nil {
		return before, schema.Database{}, err
	}
	after, err := schema.InspectSQLite(ctx, db, "demo after")
	return before, after, err
}
