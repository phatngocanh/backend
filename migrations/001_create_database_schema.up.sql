-- Create users table
CREATE TABLE `users` (
  `id` int NOT NULL AUTO_INCREMENT,
  `username` varchar(50) NOT NULL,
  `password` varchar(255) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `username` (`username`)
);

-- Create customers table
CREATE TABLE `customers` (
  `id` int NOT NULL AUTO_INCREMENT,
  `code` varchar(10) NOT NULL COMMENT 'Mã khách hàng (KH00001)',
  `name` varchar(255) NOT NULL,
  `phone` varchar(30) DEFAULT NULL,
  `address` varchar(255) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_customers_code` (`code`)
);

-- Create product_categories table
CREATE TABLE `product_categories` (
  `id` int NOT NULL AUTO_INCREMENT,
  `name` varchar(255) NOT NULL COMMENT 'Tên danh mục',
  `code` varchar(50) NOT NULL COMMENT 'Mã danh mục',
  `description` text COMMENT 'Mô tả danh mục',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `code` (`code`)
);

-- Create units_of_measure table
CREATE TABLE `units_of_measure` (
  `id` int NOT NULL AUTO_INCREMENT,
  `name` varchar(100) NOT NULL COMMENT 'Tên đơn vị (VD: Thùng, Cái, ML)',
  `code` varchar(20) NOT NULL COMMENT 'Mã đơn vị (VD: THUNG, CAI, ML)',
  `description` text COMMENT 'Mô tả đơn vị',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `code` (`code`)
);

-- Create products table
CREATE TABLE `products` (
  `id` int NOT NULL AUTO_INCREMENT,
  `code` varchar(10) NOT NULL COMMENT 'Mã sản phẩm (SP00001)',
  `name` varchar(255) NOT NULL,
  `cost` decimal(10,3) NOT NULL DEFAULT '0.000' COMMENT 'Giá vốn của sản phẩm (VND)',
  `category_id` int DEFAULT NULL COMMENT 'Danh mục sản phẩm',
  `unit_id` int DEFAULT NULL COMMENT 'Đơn vị tính',
  `description` text COMMENT 'Mô tả chi tiết sản phẩm',
  `operation_type` enum('MANUFACTURING','PACKAGING','PURCHASE') NOT NULL DEFAULT 'MANUFACTURING' COMMENT 'Loại sản phẩm: MANUFACTURING (sản xuất) hoặc PACKAGING (đóng gói) hoặc PURCHASE (mua nguyên liệu)',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_products_code` (`code`),
  KEY `category_id` (`category_id`),
  KEY `unit_id` (`unit_id`),
  CONSTRAINT `products_ibfk_1` FOREIGN KEY (`category_id`) REFERENCES `product_categories` (`id`),
  CONSTRAINT `products_ibfk_2` FOREIGN KEY (`unit_id`) REFERENCES `units_of_measure` (`id`)
);

-- Create inventory table
CREATE TABLE `inventory` (
  `id` int NOT NULL AUTO_INCREMENT,
  `product_id` int NOT NULL,
  `quantity` int NOT NULL DEFAULT '0',
  `version` varchar(36) NOT NULL COMMENT 'UUID version của inventory, thay đổi mỗi khi có thay đổi quantity để đảm bảo consistency khi FE tạo đơn hàng',
  PRIMARY KEY (`id`),
  UNIQUE KEY `unique_product_inventory` (`product_id`),
  CONSTRAINT `inventory_ibfk_1` FOREIGN KEY (`product_id`) REFERENCES `products` (`id`) ON DELETE CASCADE,
  CONSTRAINT `check_inventory_quantity` CHECK ((`quantity` >= 0))
);

-- Create inventory_histories table
CREATE TABLE `inventory_histories` (
  `id` int NOT NULL AUTO_INCREMENT,
  `product_id` int NOT NULL,
  `quantity` int NOT NULL COMMENT 'Số lượng nhập',
  `importer_name` varchar(255) NOT NULL COMMENT 'Tên người nhập',
  `imported_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP COMMENT 'Thời gian nhập',
  `note` text COMMENT 'Ghi chú về lần nhập hàng',
  `final_quantity` int NOT NULL DEFAULT '0',
  `reference_id` int DEFAULT NULL COMMENT 'ID tham chiếu đến đơn hàng hoặc nguồn khác',
  PRIMARY KEY (`id`),
  KEY `product_id` (`product_id`),
  CONSTRAINT `inventory_histories_ibfk_1` FOREIGN KEY (`product_id`) REFERENCES `products` (`id`) ON DELETE CASCADE
);

-- Create product_images table
CREATE TABLE `product_images` (
  `id` int NOT NULL AUTO_INCREMENT,
  `product_id` int NOT NULL,
  `image_key` varchar(500) NOT NULL COMMENT 'S3 object key cho hình ảnh',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `product_id` (`product_id`),
  CONSTRAINT `product_images_ibfk_1` FOREIGN KEY (`product_id`) REFERENCES `products` (`id`) ON DELETE CASCADE
);

-- Create product_boms table
CREATE TABLE `product_boms` (
  `id` int NOT NULL AUTO_INCREMENT,
  `parent_product_id` int NOT NULL COMMENT 'The finished product that is built',
  `component_product_id` int NOT NULL COMMENT 'The component/material needed',
  `quantity` int NOT NULL COMMENT 'How many units of component needed to make 1 unit of parent',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `unique_parent_component` (`parent_product_id`,`component_product_id`),
  KEY `component_product_id` (`component_product_id`),
  CONSTRAINT `product_boms_ibfk_1` FOREIGN KEY (`parent_product_id`) REFERENCES `products` (`id`) ON DELETE CASCADE,
  CONSTRAINT `product_boms_ibfk_2` FOREIGN KEY (`component_product_id`) REFERENCES `products` (`id`) ON DELETE CASCADE
);

-- Create inventory_receipts table
CREATE TABLE `inventory_receipts` (
  `id` int NOT NULL AUTO_INCREMENT,
  `code` varchar(10) NOT NULL,
  `user_id` int NOT NULL,
  `receipt_date` datetime DEFAULT CURRENT_TIMESTAMP,
  `notes` text,
  `total_items` int DEFAULT '0',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `code` (`code`),
  KEY `user_id` (`user_id`),
  CONSTRAINT `inventory_receipts_ibfk_1` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
);

-- Create inventory_receipt_items table
CREATE TABLE `inventory_receipt_items` (
  `id` int NOT NULL AUTO_INCREMENT,
  `inventory_receipt_id` int NOT NULL,
  `product_id` int NOT NULL,
  `quantity` int NOT NULL,
  `unit_cost` decimal(10,3) DEFAULT NULL,
  `notes` text,
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `inventory_receipt_id` (`inventory_receipt_id`),
  KEY `product_id` (`product_id`),
  CONSTRAINT `inventory_receipt_items_ibfk_1` FOREIGN KEY (`inventory_receipt_id`) REFERENCES `inventory_receipts` (`id`) ON DELETE CASCADE,
  CONSTRAINT `inventory_receipt_items_ibfk_2` FOREIGN KEY (`product_id`) REFERENCES `products` (`id`)
);

-- Create orders table
CREATE TABLE `orders` (
  `id` int NOT NULL AUTO_INCREMENT,
  `code` varchar(10) NOT NULL COMMENT 'Mã đơn hàng (DH00001)',
  `customer_id` int NOT NULL COMMENT 'Khách hàng',
  `order_date` datetime NOT NULL COMMENT 'Ngày đặt hàng',
  `note` text COMMENT 'Ghi chú',
  `total_original_cost` int NOT NULL COMMENT 'Tổng giá vốn sản phẩm',
  `total_sales_revenue` int NOT NULL COMMENT 'Tổng doanh thu',
  `additional_cost` int NOT NULL COMMENT 'Chi phí phát sinh',
  `additional_cost_note` text COMMENT 'Ghi chú chi phí phát sinh',
  `tax_percent` int NOT NULL COMMENT 'Thuế suất',
  `delivery_status` varchar(20) NOT NULL DEFAULT 'PENDING' COMMENT 'Trạng thái giao hàng',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_orders_code` (`code`),
  KEY `orders_ibfk_1` (`customer_id`),
  CONSTRAINT `orders_ibfk_1` FOREIGN KEY (`customer_id`) REFERENCES `customers` (`id`),
  CONSTRAINT `orders_chk_1` CHECK ((`delivery_status` in (_utf8mb4'PENDING',_utf8mb4'DELIVERED',_utf8mb4'UNPAID',_utf8mb4'COMPLETED'))),
  CONSTRAINT `orders_chk_2` CHECK ((`delivery_status` in (_utf8mb4'PENDING',_utf8mb4'DELIVERED',_utf8mb4'UNPAID',_utf8mb4'COMPLETED')))
);

-- Create order_items table
CREATE TABLE `order_items` (
  `id` int NOT NULL AUTO_INCREMENT,
  `order_id` int NOT NULL COMMENT 'Đơn hàng',
  `product_id` int NOT NULL COMMENT 'Sản phẩm',
  `quantity` int NOT NULL COMMENT 'Số lượng',
  `selling_price` int NOT NULL COMMENT 'Giá bán',
  `original_price` int NOT NULL COMMENT 'Giá vốn',
  `discount_percent` int NOT NULL COMMENT 'Chiết khấu',
  `final_amount` int NOT NULL COMMENT 'Tổng tiền',
  PRIMARY KEY (`id`),
  KEY `order_items_ibfk_2` (`product_id`),
  KEY `order_items_ibfk_1` (`order_id`),
  CONSTRAINT `order_items_ibfk_1` FOREIGN KEY (`order_id`) REFERENCES `orders` (`id`) ON DELETE CASCADE,
  CONSTRAINT `order_items_ibfk_2` FOREIGN KEY (`product_id`) REFERENCES `products` (`id`)
);

-- Create order_images table
CREATE TABLE `order_images` (
  `id` int NOT NULL AUTO_INCREMENT,
  `order_id` int NOT NULL,
  `image_key` varchar(500) NOT NULL COMMENT 'S3 object key for the image',
  PRIMARY KEY (`id`),
  KEY `order_id` (`order_id`),
  CONSTRAINT `order_images_ibfk_1` FOREIGN KEY (`order_id`) REFERENCES `orders` (`id`) ON DELETE CASCADE
);

-- Insert initial product categories
INSERT INTO `product_categories` (`name`, `code`, `description`) VALUES
('Thùng chứa', 'THUNG', 'Các loại thùng dùng để chứa hóa chất'),
('Nhãn mác', 'NHAN', 'Các loại nhãn dán sản phẩm'),
('Hóa chất', 'HOA_CHAT', 'Các loại hóa chất nguyên liệu'),
('Màng co', 'MANG_CO', 'Màng co để đóng gói sản phẩm'),
('Nắp chai', 'NAP', 'Các loại nắp đậy chai'),
('Chai lọ', 'CHAI', 'Các loại chai đựng sản phẩm'),
('Chai thành phẩm', 'CHAI_THANH_PHAM', 'Chai thành phẩm đã hoàn thiện'),
('Thùng thành phẩm', 'THUNG_THANH_PHAM', 'Thùng thành phẩm đã hoàn thiện');

-- Insert initial units of measure
INSERT INTO `units_of_measure` (`name`, `code`, `description`) VALUES
('thùng', 'THUNG', 'Đơn vị tính cho thùng chứa'),
('cái', 'CAI', 'Đơn vị tính cho nhãn, nắp, chai'),
('mililit', 'ML', 'Đơn vị tính cho hóa chất (đã chuẩn hóa từ L/ML)'),
('gam', 'GAM', 'Đơn vị tính theo khối lượng'),
('centimet', 'CM', 'Đơn vị tính cho màng co'); 