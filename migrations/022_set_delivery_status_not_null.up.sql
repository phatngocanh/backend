-- First, update any existing NULL values to 'PENDING'
UPDATE `orders` SET `delivery_status` = 'PENDING' WHERE `delivery_status` IS NULL;

-- Then, alter the column to be NOT NULL with DEFAULT 'PENDING'
ALTER TABLE `orders` 
MODIFY COLUMN `delivery_status` VARCHAR(20) NOT NULL DEFAULT 'PENDING'
CHECK (delivery_status IN ('PENDING', 'DELIVERED', 'UNPAID', 'COMPLETED'))
COMMENT 'Trạng thái giao hàng'; 