-- Add min_quantity column to products table
ALTER TABLE `products` ADD COLUMN `min_quantity` int NOT NULL DEFAULT 0 COMMENT 'Số lượng tồn kho tối thiểu'; 