-- Create Database
CREATE DATABASE IF NOT EXISTS evermos_db;
USE evermos_db;

-- Table: users
CREATE TABLE IF NOT EXISTS users (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    nama VARCHAR(255) NOT NULL,
    kata_sandi VARCHAR(255) NOT NULL,
    notelp VARCHAR(15) UNIQUE NOT NULL,
    tanggal_lahir DATETIME,
    jenis_kelamin CHAR(1),
    tentang TEXT,
    pekerjaan VARCHAR(100),
    email VARCHAR(100) UNIQUE NOT NULL,
    id_provinsi VARCHAR(100),
    id_kota VARCHAR(100),
    is_admin BOOLEAN DEFAULT FALSE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    INDEX idx_email (email),
    INDEX idx_notelp (notelp),
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Table: tokos
CREATE TABLE IF NOT EXISTS tokos (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    nama_toko VARCHAR(255) NOT NULL,
    url_foto VARCHAR(255),
    id_user BIGINT UNSIGNED NOT NULL UNIQUE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    FOREIGN KEY (id_user) REFERENCES users(id) ON DELETE CASCADE,
    INDEX idx_id_user (id_user),
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Table: alamats
CREATE TABLE IF NOT EXISTS alamats (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    id_user BIGINT UNSIGNED NOT NULL,
    judul_alamat VARCHAR(255) NOT NULL,
    nama_penerima VARCHAR(255) NOT NULL,
    notelp VARCHAR(15) NOT NULL,
    detail_alamat TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    FOREIGN KEY (id_user) REFERENCES users(id) ON DELETE CASCADE,
    INDEX idx_id_user (id_user),
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Table: categories
CREATE TABLE IF NOT EXISTS categories (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    nama_category VARCHAR(255) UNIQUE NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    INDEX idx_nama_category (nama_category),
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Table: products
CREATE TABLE IF NOT EXISTS products (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    nama_produk VARCHAR(255) NOT NULL,
    slug VARCHAR(255) UNIQUE NOT NULL,
    harga_reseller VARCHAR(255) NOT NULL,
    harga_konsumen VARCHAR(255) NOT NULL,
    stok INT NOT NULL,
    deskripsi TEXT,
    id_toko BIGINT UNSIGNED NOT NULL,
    id_category BIGINT UNSIGNED NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    FOREIGN KEY (id_toko) REFERENCES tokos(id) ON DELETE CASCADE,
    FOREIGN KEY (id_category) REFERENCES categories(id) ON DELETE RESTRICT,
    INDEX idx_nama_produk (nama_produk),
    INDEX idx_slug (slug),
    INDEX idx_id_toko (id_toko),
    INDEX idx_id_category (id_category),
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Table: foto_products
CREATE TABLE IF NOT EXISTS foto_products (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    id_product BIGINT UNSIGNED NOT NULL,
    url VARCHAR(255) NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    FOREIGN KEY (id_product) REFERENCES products(id) ON DELETE CASCADE,
    INDEX idx_id_product (id_product),
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Table: trxes
CREATE TABLE IF NOT EXISTS trxes (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    id_user BIGINT UNSIGNED NOT NULL,
    alamat_kirim BIGINT UNSIGNED NOT NULL,
    harga_total INT NOT NULL,
    kode_invoice VARCHAR(255) UNIQUE NOT NULL,
    method_bayar VARCHAR(255) NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    FOREIGN KEY (id_user) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (alamat_kirim) REFERENCES alamats(id) ON DELETE RESTRICT,
    INDEX idx_id_user (id_user),
    INDEX idx_kode_invoice (kode_invoice),
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Table: log_products
CREATE TABLE IF NOT EXISTS log_products (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    id_product BIGINT UNSIGNED NOT NULL,
    nama_produk VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    harga_reseller VARCHAR(255) NOT NULL,
    harga_konsumen VARCHAR(255) NOT NULL,
    deskripsi TEXT,
    id_toko BIGINT UNSIGNED NOT NULL,
    id_category BIGINT UNSIGNED NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    FOREIGN KEY (id_product) REFERENCES products(id) ON DELETE RESTRICT,
    FOREIGN KEY (id_toko) REFERENCES tokos(id) ON DELETE RESTRICT,
    FOREIGN KEY (id_category) REFERENCES categories(id) ON DELETE RESTRICT,
    INDEX idx_id_product (id_product),
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Table: detail_trxes
CREATE TABLE IF NOT EXISTS detail_trxes (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    id_trx BIGINT UNSIGNED NOT NULL,
    id_log_product BIGINT UNSIGNED NOT NULL,
    id_toko BIGINT UNSIGNED NOT NULL,
    kuantitas INT NOT NULL,
    harga_total INT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    FOREIGN KEY (id_trx) REFERENCES trxes(id) ON DELETE CASCADE,
    FOREIGN KEY (id_log_product) REFERENCES log_products(id) ON DELETE RESTRICT,
    FOREIGN KEY (id_toko) REFERENCES tokos(id) ON DELETE RESTRICT,
    INDEX idx_id_trx (id_trx),
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Insert sample categories
INSERT INTO categories (nama_category) VALUES
('Fashion Muslim'),
('Elektronik'),
('Makanan & Minuman'),
('Kecantikan'),
('Kesehatan');

-- Insert admin user (password: admin123)
-- Note: Password hash untuk 'admin123' menggunakan bcrypt
INSERT INTO users (nama, kata_sandi, notelp, email, is_admin, tanggal_lahir) VALUES
('Admin', '$2a$10$XOPbrlUPQdwdJUpSrIF6X.LbE14qsMmKGhM1A8W9iqaG6eFRWZIYy', '08123456789', 'admin@evermos.com', TRUE, '1990-01-01');

-- Insert toko untuk admin
INSERT INTO tokos (nama_toko, url_foto, id_user) VALUES
('Admin Store', 'https://via.placeholder.com/150', 1);