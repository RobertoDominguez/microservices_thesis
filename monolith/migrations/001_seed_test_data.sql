-- Test users
-- Password for all users: 123456
-- bcrypt hash generated for: 123456

INSERT INTO users (id, name, email, password, role, created_at, updated_at)
VALUES
(1, 'Seller Test', 'seller@test.com', '$2a$10$cErECjH.zw9QHKHK6.kFiu6BCFQwQnKaEHU5Q8jPhlPAhVflUEUPa', 'seller', NOW(), NOW()),
(2, 'Customer Test', 'customer@test.com', '$2a$10$cErECjH.zw9QHKHK6.kFiu6BCFQwQnKaEHU5Q8jPhlPAhVflUEUPa', 'customer', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- Test products

INSERT INTO products (id, seller_id, name, description, price, category, created_at, updated_at)
VALUES
(1, 1, 'Burger Combo', 'Burger with fries and a drink', 12.50, 'Food', NOW(), NOW()),
(2, 1, 'Chicken Bucket', 'Family fried chicken combo', 25.90, 'Food', NOW(), NOW()),
(3, 1, 'Pizza Familiar', 'Family-size pizza with cheese and pepperoni', 18.75, 'Food', NOW(), NOW()),
(4, 1, 'Laptop Lenovo', 'Laptop for work and study', 850.50, 'Electronics', NOW(), NOW()),
(5, 1, 'Mouse Gamer', 'RGB mouse for gaming', 25.00, 'Electronics', NOW(), NOW()),
(6, 1, 'Keyboard Mechanical', 'Backlit mechanical keyboard', 60.00, 'Electronics', NOW(), NOW()),
(7, 1, 'Smartphone Android', 'Mid-range smartphone', 320.00, 'Electronics', NOW(), NOW()),
(8, 1, 'Headphones Bluetooth', 'Wireless headphones', 45.00, 'Electronics', NOW(), NOW()),
(9, 1, 'Coffee Premium', 'Premium ground coffee 500g', 9.90, 'Grocery', NOW(), NOW()),
(10, 1, 'Energy Drink Pack', 'Pack of energy drinks', 15.00, 'Grocery', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- Test inventory

INSERT INTO inventories (id, product_id, quantity, reserved, created_at, updated_at)
VALUES
(1, 1, 10000000, 0, NOW(), NOW()),
(2, 2, 80, 0, NOW(), NOW()),
(3, 3, 60, 0, NOW(), NOW()),
(4, 4, 40, 0, NOW(), NOW()),
(5, 5, 120, 0, NOW(), NOW()),
(6, 6, 70, 0, NOW(), NOW()),
(7, 7, 35, 0, NOW(), NOW()),
(8, 8, 90, 0, NOW(), NOW()),
(9, 9, 200, 0, NOW(), NOW()),
(10, 10, 150, 0, NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- Reset sequences

SELECT setval('users_id_seq', (SELECT MAX(id) FROM users));
SELECT setval('products_id_seq', (SELECT MAX(id) FROM products));
SELECT setval('inventories_id_seq', (SELECT MAX(id) FROM inventories));

