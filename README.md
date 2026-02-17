# Dash Dine - Yılan Oyunu

Gerçek zamanlı çok oyunculu yılan oyunu. Go backend, React frontend ve PostgreSQL veritabanı.

## 🚀 Özellikler

- **Tek Oyunculu Mod**: 25x25 haritada kendi rekorunu kır
- **1v1 Online**: 50x50 haritada gerçek oyunculara karşı mücadele et
- **Skin Sistemi**: 16 farklı skin (renkler ve ülke bayrakları)
- **Leaderboard**: İlk 100 oyuncu sıralaması
- **Arena Küçülmesi**: Zamanla harita küçülür, heyecan artar
- **Altın Sistemi**: Oyna, kazan, skin satın al
- **Admin Paneli**: Kullanıcı yönetimi, altın ekleme, yasaklama
- **Misafir Modu**: Skor gösterimi (kayıtsız), altın kazanılmaz

## 🛠️ Teknolojiler

### Backend
- **Go** 1.21+
- **Gin** Web Framework
- **Gorilla WebSocket**
- **PostgreSQL** (Neon)
- **JWT** Authentication

### Frontend
- **React** 18
- **Vite**
- **Axios**

### Admin Panel
- **React** 18
- **Vite**
- **Ayrı Web Projesi**

## 📦 Kurulum

### 1. Veritabanı

Neon.tech üzerinden PostgreSQL veritabanı oluşturun ve bağlantı URL'sini kopyalayın.

### 2. Backend

```bash
cd backend

# .env dosyası oluştur
cp .env.example .env
# .env dosyasını düzenleyin

# Bağımlılıkları yükle
go mod tidy

# Veritabanı migrasyonları
go run cmd/server/main.go
```

### 3. Frontend

```bash
cd frontend

# Bağımlılıkları yükle
npm install

# .env dosyası oluştur
echo "VITE_API_URL=http://localhost:8080" > .env

# Geliştirme sunucusunu başlat
npm run dev
```

### 4. Admin Panel (Opsiyonel)

Admin paneli otomatik olarak **5174 portunda** çalışır.

```bash
cd admin-panel

# Bağımlılıkları yükle
npm install

# Geliştirme sunucusunu başlat (5174 portunda)
npm run dev
```

Admin paneline erişim: `http://localhost:5174`

## 🌐 Local Ağda Yayınlama

Aynı WiFi'daki cihazlarla test etmek için:

### 1. Backend'i IP adresiyle başlat:
```bash
cd backend
go run cmd/server/main.go
# Tarayıcıda gösterilen IP adresini not et (örn: 192.168.1.100)
```

### 2. Frontend .env dosyasını güncelle:
```
VITE_API_URL=http://192.168.1.100:8080
```

### 3. Frontend'i host modunda çalıştır:
```bash
cd frontend
npm run dev -- --host
```

### 4. Aynı ağdaki diğer cihazlar şu adresten erişebilir:
- Frontend: `http://192.168.1.100:5173`
- Backend: `http://192.168.1.100:8080`

## 🎮 Oyna

1. `http://localhost:5173` adresine git
2. Kayıt ol veya misafir olarak giriş yap
3. Tek oyunculu veya 1v1 mod seç
4. WASD veya yön tuşlarıyla oyna!

## 🏗️ Deployment

### Backend (VPS)

```bash
# Build
cd backend
go build -o dashdine cmd/server/main.go

# Çalıştır
./dashdine
```

### Frontend (Vercel)

```bash
cd frontend
npm run build

# Vercel CLI ile deploy
vercel --prod
```

## 🗄️ Veritabanı Şeması

### Tablolar
- `users` - Kullanıcı bilgileri
- `skins` - Skin kataloğu
- `user_skins` - Kullanıcı skin ilişkisi
- `games` - Oyun geçmişi
- `leaderboard` - Materyalize view

## 📝 Çevre Değişkenleri

```env
DATABASE_URL=postgresql://...
JWT_SECRET=your-secret-key
PORT=8080
ENV=production
VITE_API_URL=https://api.yourdomain.com
```

## 🐛 Hata Ayıklama

```bash
# Backend logları
tail -f logs/app.log

# WebSocket test
wscat -c ws://localhost:8080/ws/game

# PostgreSQL bağlantı testi
psql $DATABASE_URL -c "SELECT 1"
```

## 📄 Lisans

MIT License