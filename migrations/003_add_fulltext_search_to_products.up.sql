-- Add FULLTEXT index to products name field for better search performance
ALTER TABLE products ADD FULLTEXT(name); 