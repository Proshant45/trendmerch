-- +goose Up
-- Development-only conversion from the original whole-taka schema to poisha.
UPDATE products SET base_price = base_price * 100;
UPDATE product_variants SET price_override = price_override * 100 WHERE price_override IS NOT NULL;
UPDATE drops SET advance_amount = advance_amount * 100 WHERE advance_amount IS NOT NULL;
UPDATE drop_products SET drop_price = drop_price * 100 WHERE drop_price IS NOT NULL;
UPDATE orders SET
    subtotal = subtotal * 100,
    delivery_charge = delivery_charge * 100,
    discount = discount * 100,
    total = total * 100,
    advance_required = advance_required * 100,
    amount_due = amount_due * 100;
UPDATE order_items SET unit_price = unit_price * 100, line_total = line_total * 100;

-- +goose Down
UPDATE order_items SET unit_price = unit_price / 100, line_total = line_total / 100;
UPDATE orders SET
    subtotal = subtotal / 100,
    delivery_charge = delivery_charge / 100,
    discount = discount / 100,
    total = total / 100,
    advance_required = advance_required / 100,
    amount_due = amount_due / 100;
UPDATE drop_products SET drop_price = drop_price / 100 WHERE drop_price IS NOT NULL;
UPDATE drops SET advance_amount = advance_amount / 100 WHERE advance_amount IS NOT NULL;
UPDATE product_variants SET price_override = price_override / 100 WHERE price_override IS NOT NULL;
UPDATE products SET base_price = base_price / 100;
