-- Database şema kontrolü ve düzeltme scripti
-- Bu scripti PostgreSQL veritabanınızda çalıştırın

-- 1. Mevcut tablo yapısını kontrol et
SELECT column_name, data_type 
FROM information_schema.columns 
WHERE table_name = 'users';

-- 2. Eksik kolonları ekle
-- is_banned kolonu (yoksa)
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_name='users' AND column_name='is_banned') THEN
        ALTER TABLE users ADD COLUMN is_banned BOOLEAN DEFAULT FALSE;
        RAISE NOTICE 'is_banned kolonu eklendi';
    ELSE
        RAISE NOTICE 'is_banned kolonu zaten var';
    END IF;
END $$;

-- is_admin kolonu (yoksa)
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_name='users' AND column_name='is_admin') THEN
        ALTER TABLE users ADD COLUMN is_admin BOOLEAN DEFAULT FALSE;
        RAISE NOTICE 'is_admin kolonu eklendi';
    ELSE
        RAISE NOTICE 'is_admin kolonu zaten var';
    END IF;
END $$;

-- 3. Admin kullanıcısını oluştur veya güncelle
-- Önce kullanıcı var mı kontrol et
DO $$
DECLARE
    user_exists BOOLEAN;
BEGIN
    SELECT EXISTS(SELECT 1 FROM users WHERE username = 'ygzkrblt') INTO user_exists;
    
    IF user_exists THEN
        -- Mevcut kullanıcıyı admin yap
        UPDATE users 
        SET is_admin = TRUE, 
            password_hash = '$2a$10$YourHashedPasswordHere'
        WHERE username = 'ygzkrblt';
        RAISE NOTICE 'Mevcut kullanıcı admin olarak güncellendi';
    ELSE
        -- Yeni admin kullanıcısı oluştur
        -- Not: Şifre '7799872344tr' olarak hashlenmeli
        INSERT INTO users (username, email, password_hash, is_guest, is_admin, selected_skin_id)
        VALUES ('ygzkrblt', 'admin@dashdine.com', '$2a$10$YourHashedPasswordHere', FALSE, TRUE, 1);
        RAISE NOTICE 'Yeni admin kullanıcısı oluşturuldu';
    END IF;
END $$;

-- 4. Skin fiyatlarını güncelle
UPDATE skins SET price = 300 WHERE type = 'color' AND price = 75;
UPDATE skins SET price = 1000 WHERE type = 'flag' AND price = 300;

-- 5. Tüm kullanıcıları listele
SELECT id, username, email, gold, is_guest, is_banned, is_admin, created_at 
FROM users;
