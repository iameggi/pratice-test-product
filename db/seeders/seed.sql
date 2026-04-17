SET FOREIGN_KEY_CHECKS = 0;

TRUNCATE TABLE products;
TRUNCATE TABLE type_products;

SET FOREIGN_KEY_CHECKS = 1;

INSERT INTO type_products (id, name, description) VALUES
(1, 'Sayuran', 'Produk sayuran segar'),
(2, 'Protein', 'Sumber protein hewani dan nabati'),
(3, 'Buah', 'Buah-buahan segar'),
(4, 'Snack', 'Makanan ringan'),
(5, 'Minuman', 'Minuman siap konsumsi'),
(6, 'Sembako', 'Kebutuhan pokok'),
(7, 'Frozen Food', 'Makanan beku'),
(8, 'Bumbu Dapur', 'Bumbu dan rempah'),
(9, 'Produk Susu', 'Susu dan olahannya'),
(10, 'Roti & Bakery', 'Roti dan kue');

INSERT INTO products (name, sku, type_product_id, description, unit, stock, price) VALUES
('Bayam Segar', 'SKU001', 1, 'Bayam hijau segar', 'ikat', 50, 5000),
('Wortel Organik', 'SKU002', 1, 'Wortel segar', 'kg', 40, 12000),
('Daging Ayam Fillet', 'SKU003', 2, 'Ayam tanpa tulang', 'kg', 30, 45000),
('Telur Ayam Negeri', 'SKU004', 2, 'Telur segar', 'pcs', 200, 2000),
('Apel Fuji', 'SKU005', 3, 'Apel impor manis', 'kg', 25, 30000),
('Pisang Cavendish', 'SKU006', 3, 'Pisang segar', 'sisir', 20, 25000),
('Keripik Kentang', 'SKU007', 4, 'Snack kentang renyah', 'pcs', 100, 10000),
('Biskuit Coklat', 'SKU008', 4, 'Biskuit isi coklat', 'pcs', 80, 12000),
('Air Mineral 600ml', 'SKU009', 5, 'Air minum kemasan', 'pcs', 150, 3000),
('Teh Botol', 'SKU010', 5, 'Minuman teh siap minum', 'pcs', 120, 5000),
('Beras Premium', 'SKU011', 6, 'Beras kualitas premium', 'kg', 60, 14000),
('Gula Pasir', 'SKU012', 6, 'Gula putih bersih', 'kg', 70, 13000),
('Nugget Ayam', 'SKU013', 7, 'Nugget siap goreng', 'pcs', 40, 35000),
('Sosis Sapi', 'SKU014', 7, 'Sosis beku', 'pcs', 45, 30000),
('Bawang Merah', 'SKU015', 8, 'Bumbu dapur utama', 'kg', 50, 28000),
('Cabai Merah', 'SKU016', 8, 'Cabai pedas segar', 'kg', 35, 40000),
('Susu UHT 1L', 'SKU017', 9, 'Susu cair siap minum', 'liter', 55, 18000),
('Keju Cheddar', 'SKU018', 9, 'Keju olahan', 'pcs', 30, 25000),
('Roti Tawar', 'SKU019', 10, 'Roti tanpa isi', 'pcs', 40, 15000),
('Donat Coklat', 'SKU020', 10, 'Donat topping coklat', 'pcs', 60, 8000);