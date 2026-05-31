-- Create table for product categories and link to products

CREATE TABLE IF NOT EXISTS product_categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(32) NOT NULL UNIQUE
);

INSERT INTO product_categories (code) VALUES
('CLOTHING'),
('SHOES'),
('ACCESSORIES');

ALTER TABLE products ADD COLUMN category_id UUID REFERENCES product_categories(id);

UPDATE products SET category_id = (SELECT id FROM product_categories WHERE code = 'CLOTHING') WHERE code = 'PROD001';
UPDATE products SET category_id = (SELECT id FROM product_categories WHERE code = 'SHOES') WHERE code = 'PROD002';
UPDATE products SET category_id = (SELECT id FROM product_categories WHERE code = 'ACCESSORIES') WHERE code = 'PROD003';
UPDATE products SET category_id = (SELECT id FROM product_categories WHERE code = 'CLOTHING') WHERE code = 'PROD004';
UPDATE products SET category_id = (SELECT id FROM product_categories WHERE code = 'ACCESSORIES') WHERE code = 'PROD005';
UPDATE products SET category_id = (SELECT id FROM product_categories WHERE code = 'SHOES') WHERE code = 'PROD006';
UPDATE products SET category_id = (SELECT id FROM product_categories WHERE code = 'CLOTHING') WHERE code = 'PROD007';
UPDATE products SET category_id = (SELECT id FROM product_categories WHERE code = 'ACCESSORIES') WHERE code = 'PROD008';

ALTER TABLE products ADD CONSTRAINT fk_products_categories FOREIGN KEY (category_id) REFERENCES product_categories(id);
