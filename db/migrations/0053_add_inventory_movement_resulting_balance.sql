-- +goose Up
ALTER TABLE inventory_movements
    ADD COLUMN resulting_on_hand_quantity int;

WITH running_balances AS (
    SELECT id,
           SUM(quantity_delta) OVER (
               PARTITION BY variant_id, location_id
               ORDER BY id
               ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW
           ) AS resulting_on_hand_quantity
    FROM inventory_movements
)
UPDATE inventory_movements movements
SET resulting_on_hand_quantity = running_balances.resulting_on_hand_quantity
FROM running_balances
WHERE running_balances.id = movements.id;

ALTER TABLE inventory_movements
    ALTER COLUMN resulting_on_hand_quantity SET NOT NULL,
    ADD CONSTRAINT inventory_movements_resulting_on_hand_nonnegative
        CHECK (resulting_on_hand_quantity >= 0);

-- +goose Down
ALTER TABLE inventory_movements
    DROP CONSTRAINT IF EXISTS inventory_movements_resulting_on_hand_nonnegative,
    DROP COLUMN IF EXISTS resulting_on_hand_quantity;
