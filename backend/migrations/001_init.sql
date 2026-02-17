-- Users table
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(32) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE,
    password_hash VARCHAR(255),
    gold INTEGER DEFAULT 0,
    is_guest BOOLEAN DEFAULT FALSE,
    is_banned BOOLEAN DEFAULT FALSE,
    is_admin BOOLEAN DEFAULT FALSE,
    selected_skin_id INTEGER DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_login TIMESTAMP
);

-- Eksik kolonları ekle (eğer tablo zaten varsa)
DO $$
BEGIN
    -- is_banned kolonunu ekle (yoksa)
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_name='users' AND column_name='is_banned') THEN
        ALTER TABLE users ADD COLUMN is_banned BOOLEAN DEFAULT FALSE;
    END IF;
    
    -- is_admin kolonunu ekle (yoksa)
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_name='users' AND column_name='is_admin') THEN
        ALTER TABLE users ADD COLUMN is_admin BOOLEAN DEFAULT FALSE;
    END IF;
END $$;

-- Skins table
CREATE TABLE IF NOT EXISTS skins (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    type VARCHAR(20) NOT NULL CHECK (type IN ('color', 'flag')),
    price INTEGER NOT NULL,
    body_color VARCHAR(7),
    head_color VARCHAR(7),
    flag_pattern JSONB,
    country_code VARCHAR(2),
    min_snake_length INTEGER DEFAULT 0
);

-- User skins table
CREATE TABLE IF NOT EXISTS user_skins (
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    skin_id INTEGER REFERENCES skins(id) ON DELETE CASCADE,
    purchased_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, skin_id)
);

-- Games table
CREATE TABLE IF NOT EXISTS games (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    player1_id INTEGER REFERENCES users(id),
    player2_id INTEGER REFERENCES users(id),
    winner_id INTEGER REFERENCES users(id),
    player1_score INTEGER DEFAULT 0,
    player2_score INTEGER DEFAULT 0,
    gold_earned_p1 INTEGER DEFAULT 0,
    gold_earned_p2 INTEGER DEFAULT 0,
    duration_seconds INTEGER,
    played_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create default skins
INSERT INTO skins (name, type, price, body_color, head_color, flag_pattern, country_code, min_snake_length) VALUES
-- Default gray (sadece 1 tane)
('Gri Yılan', 'color', 0, '#808080', '#A9A9A9', NULL, NULL, 0),
-- Normal colors (300 gold)
('Ateş', 'color', 300, '#FF4500', '#FFD700', NULL, NULL, 0),
('Okyanus', 'color', 300, '#1E90FF', '#00CED1', NULL, NULL, 0),
('Orman', 'color', 300, '#228B22', '#32CD32', NULL, NULL, 0),
('Mor Gölge', 'color', 300, '#800080', '#DA70D6', NULL, NULL, 0),
('Gece', 'color', 300, '#191970', '#4169E1', NULL, NULL, 0),
('Gün Batımı', 'color', 300, '#FF6347', '#FFA500', NULL, NULL, 0),
-- Flag skins (1000 gold)
('Türkiye', 'flag', 1000, '#E30A17', '#FFFFFF', '{"pattern": "crescent_star", "color1": "#E30A17", "color2": "#FFFFFF"}', 'TR', 7),
('ABD', 'flag', 1000, '#B22234', '#3C3B6E', '{"pattern": "stars_stripes", "color1": "#B22234", "color2": "#FFFFFF", "color3": "#3C3B6E"}', 'US', 7),
('Almanya', 'flag', 1000, '#000000', '#DD0000', '{"pattern": "horizontal_tri", "color1": "#000000", "color2": "#DD0000", "color3": "#FFCE00"}', 'DE', 7),
('Japonya', 'flag', 1000, '#BC002D', '#FFFFFF', '{"pattern": "circle", "color1": "#FFFFFF", "color2": "#BC002D"}', 'JP', 7),
('İngiltere', 'flag', 1000, '#012169', '#FFFFFF', '{"pattern": "union_jack", "color1": "#012169", "color2": "#FFFFFF", "color3": "#C8102E"}', 'GB', 7),
('Fransa', 'flag', 1000, '#0055A4', '#FFFFFF', '{"pattern": "vertical_tri", "color1": "#0055A4", "color2": "#FFFFFF", "color3": "#EF4135"}', 'FR', 7),
('İtalya', 'flag', 1000, '#009246', '#FFFFFF', '{"pattern": "vertical_tri", "color1": "#009246", "color2": "#FFFFFF", "color3": "#CE2B37"}', 'IT', 7),
('Brezilya', 'flag', 1000, '#009739', '#FEDD00', '{"pattern": "diamond", "color1": "#009739", "color2": "#FEDD00", "color3": "#012169"}', 'BR', 7),
('Kanada', 'flag', 1000, '#FF0000', '#FFFFFF', '{"pattern": "maple_leaf", "color1": "#FF0000", "color2": "#FFFFFF"}', 'CA', 7),
('Güney Kore', 'flag', 1000, '#0047A0', '#FFFFFF', '{"pattern": "taegeuk", "color1": "#FFFFFF", "color2": "#000000", "color3": "#0047A0", "color4": "#CD2E3A"}', 'KR', 7)
ON CONFLICT (id) DO NOTHING;

-- Create index for leaderboard
CREATE INDEX IF NOT EXISTS idx_users_gold ON users(gold DESC) WHERE is_guest = FALSE;

-- Create materialized view for leaderboard
CREATE MATERIALIZED VIEW IF NOT EXISTS leaderboard AS
SELECT 
    id, 
    username, 
    gold,
    ROW_NUMBER() OVER (ORDER BY gold DESC) as rank
FROM users 
WHERE is_guest = FALSE
ORDER BY gold DESC
LIMIT 100;

-- Create index on leaderboard
CREATE UNIQUE INDEX IF NOT EXISTS idx_leaderboard_id ON leaderboard(id);

-- Function to refresh leaderboard
CREATE OR REPLACE FUNCTION refresh_leaderboard()
RETURNS void AS $$
BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY leaderboard;
END;
$$ LANGUAGE plpgsql;