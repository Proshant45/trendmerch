-- +goose Up
ALTER TABLE courier_events ADD COLUMN reason text;
ALTER TABLE courier_events ADD COLUMN return_type text;
ALTER TABLE courier_events ADD COLUMN delivery_fee integer CHECK (delivery_fee >= 0);

-- +goose Down
ALTER TABLE courier_events DROP COLUMN IF EXISTS delivery_fee;
ALTER TABLE courier_events DROP COLUMN IF EXISTS return_type;
ALTER TABLE courier_events DROP COLUMN IF EXISTS reason;
