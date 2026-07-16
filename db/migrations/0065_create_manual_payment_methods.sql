-- +goose Up
CREATE TABLE manual_payment_methods (
    method text PRIMARY KEY,
    enabled boolean NOT NULL DEFAULT false,
    display_label text NOT NULL,
    destination text NOT NULL DEFAULT '',
    instructions text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT manual_payment_methods_method_check CHECK (method IN ('bkash_manual', 'nagad_manual')),
    CONSTRAINT manual_payment_methods_label_check CHECK (length(btrim(display_label)) > 0),
    CONSTRAINT manual_payment_methods_enabled_destination_check CHECK (NOT enabled OR length(btrim(destination)) > 0)
);

-- +goose Down
DROP TABLE IF EXISTS manual_payment_methods;
