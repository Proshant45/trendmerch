-- +goose Up
INSERT INTO product_variants (
    id, product_id, sku, combination_key, active, created_at, updated_at
)
SELECT
    gen_random_uuid(), product.id, product.product_code || '-0001', 'default',
    true, now(), now()
FROM products product
WHERE NOT EXISTS (
    SELECT 1 FROM product_variants variant WHERE variant.product_id = product.id
);

-- +goose Down
DELETE FROM product_variants variant
USING products product
WHERE variant.product_id = product.id
  AND variant.combination_key = 'default'
  AND variant.sku = product.product_code || '-0001'
  AND NOT EXISTS (SELECT 1 FROM variant_option_values value WHERE value.variant_id = variant.id)
  AND NOT EXISTS (SELECT 1 FROM order_items item WHERE item.variant_id = variant.id)
  AND NOT EXISTS (SELECT 1 FROM inventory_movements movement WHERE movement.variant_id = variant.id)
  AND NOT EXISTS (SELECT 1 FROM inventory_balances balance WHERE balance.variant_id = variant.id)
  AND NOT EXISTS (SELECT 1 FROM stock_reservations reservation WHERE reservation.variant_id = variant.id);
