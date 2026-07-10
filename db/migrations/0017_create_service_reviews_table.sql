-- +goose Up
CREATE TABLE service_reviews (
    id            uuid PRIMARY KEY,
    customer_id   uuid NOT NULL UNIQUE REFERENCES customers(id) ON DELETE CASCADE,
    customer_name text NOT NULL,
    location      text,
    rating        int NOT NULL CHECK (rating >= 1 AND rating <= 5),
    comment       text NOT NULL,
    status        text NOT NULL DEFAULT 'pending',
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_service_reviews_customer_id ON service_reviews (customer_id);
CREATE INDEX idx_service_reviews_status ON service_reviews (status);
CREATE INDEX idx_service_reviews_created_at ON service_reviews (created_at);

-- +goose Down
DROP TABLE IF EXISTS service_reviews;
