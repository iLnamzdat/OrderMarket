CREATE TABLE orders (
                        id           BIGSERIAL       PRIMARY KEY,
                        status       VARCHAR(20)     NOT NULL DEFAULT 'new',
                        total_price  DECIMAL(12, 2)  NOT NULL CHECK   (total_price >= 0),
                        created_at   TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
                        updated_at   TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_orders_status ON orders(status);

CREATE INDEX idx_orders_created_at ON orders(created_at);