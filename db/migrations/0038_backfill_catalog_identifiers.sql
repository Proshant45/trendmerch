-- +goose Up
UPDATE products
SET product_code = upper(substr(regexp_replace(name, '[^A-Za-z0-9]', '', 'g'), 1, 8))
    || upper(right(replace(id::text, '-', ''), 6))
WHERE product_code IS NULL OR product_code = '';

WITH variant_counts AS (
    SELECT product_id, count(*) AS total
    FROM product_variants
    GROUP BY product_id
)
UPDATE product_variants variant
SET combination_key = CASE
    WHEN counts.total = 1 THEN 'default'
    ELSE 'legacy:' || variant.id::text
END
FROM variant_counts counts
WHERE counts.product_id = variant.product_id
  AND (variant.combination_key IS NULL OR variant.combination_key = '');

WITH numbered AS (
    SELECT variant.id,
           product.product_code || '-L' || upper(right(replace(variant.id::text, '-', ''), 6)) AS generated_sku
    FROM product_variants variant
    JOIN products product ON product.id = variant.product_id
    WHERE variant.sku IS NULL OR variant.sku = ''
)
UPDATE product_variants variant
SET sku = numbered.generated_sku
FROM numbered
WHERE numbered.id = variant.id;

-- +goose Down
-- Identifiers are immutable once exposed; rollback intentionally preserves them.
SELECT 1;
