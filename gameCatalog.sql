-- Membuat database steam_catalog
CREATE DATABASE IF NOT EXISTS catalog_database;

-- Menggunakan database steam_catalog
USE catalog_database;

-- Membuat tabel games
CREATE TABLE IF NOT EXISTS games (
    id_game INT AUTO_INCREMENT PRIMARY KEY,
    nama_game VARCHAR(255) NOT NULL,
    developer VARCHAR(255) NOT NULL,
    genre VARCHAR(100) NOT NULL,
    harga DECIMAL(10,2) NOT NULL,
    image_url VARCHAR(255) NOT NULL
);

-- Menambahkan beberapa data contoh ke tabel games
INSERT INTO games (nama_game, developer, genre, harga, image_url) VALUES
('Elden Ring', 'FromSoftware', 'Action RPG', 59.99, 'images/EldenRing.jpg'),
('Valorant', 'Riot Games', 'Tactical FPS', 0.00, 'images/Valorant.jpg'),
('Hades II', 'Supergiant Games', 'Roguelike', 29.99, 'images/Hades-II.jpg'),
('Genshin Impact', 'HoYoverse', 'Action RPG', 0.00, 'images/Genshin.jpg'),
('Stardew Valley', 'ConcernedApe', 'Simulation', 14.99, 'images/StardewValley.png');

-- Menampilkan data dari tabel games
SELECT * FROM games;
