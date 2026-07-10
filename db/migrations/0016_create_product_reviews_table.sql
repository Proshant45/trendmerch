-- +goose Up
CREATE TABLE product_reviews (
    id            uuid PRIMARY KEY,
    product_id    uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    customer_id   uuid NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    customer_name text NOT NULL,
    location      text,
    rating        int NOT NULL CHECK (rating >= 1 AND rating <= 5),
    comment       text NOT NULL,
    status        text NOT NULL DEFAULT 'pending',
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_product_reviews_product_customer UNIQUE (product_id, customer_id)
);

CREATE INDEX idx_product_reviews_product_id ON product_reviews (product_id);
CREATE INDEX idx_product_reviews_customer_id ON product_reviews (customer_id);
CREATE INDEX idx_product_reviews_status ON product_reviews (status);
CREATE INDEX idx_product_reviews_created_at ON product_reviews (created_at);

-- +goose Down
DROP TABLE IF EXISTS product_reviews;
