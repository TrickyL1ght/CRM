CREATE TABLE IF NOT EXISTS orders (
    order_id SERIAL,
    sale_id INT NOT NULL REFERENCES sales(id),
    CONSTRAINT uq_indx_order_sale UNIQUE (order_id, sale_id)
);
