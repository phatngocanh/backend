-- Remove FULLTEXT index and add normal index for better LIKE performance
-- Drop the existing FULLTEXT index
ALTER TABLE products DROP INDEX name;

-- Add a normal index on the name column to speed up LIKE queries
ALTER TABLE products ADD INDEX idx_products_name (name); 