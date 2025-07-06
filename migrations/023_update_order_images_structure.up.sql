-- Update order_images table structure to match backend entity
-- Replace image_url with image_key

ALTER TABLE order_images 
DROP COLUMN image_url;

ALTER TABLE order_images 
ADD COLUMN image_key VARCHAR(500) NOT NULL COMMENT 'S3 object key for the image'; 