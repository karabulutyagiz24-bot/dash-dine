import React, { useEffect, useState } from 'react';
import axios from 'axios';
import { useAuth } from '../../contexts/AuthContext';
import './Shop.css';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

const Shop = () => {
  const [skins, setSkins] = useState([]);
  const [userSkins, setUserSkins] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [buying, setBuying] = useState(null);
  const [successMsg, setSuccessMsg] = useState('');
  const { user, updateGold, updateSelectedSkin } = useAuth();

  useEffect(() => {
    if (user) {
      fetchSkins();
    }
  }, [user]);

  const fetchSkins = async () => {
    try {
      const skinsRes = await axios.get(`${API_URL}/api/shop/skins`);
      setSkins(skinsRes.data);
      
      if (user && !user.isGuest) {
        try {
          const userSkinsRes = await axios.get(`${API_URL}/api/user/skins`);
          setUserSkins(userSkinsRes.data.map(us => us.skin_id));
        } catch (skinErr) {
          console.log('Kullanıcı skinleri alınamadı');
        }
      }
      
      setLoading(false);
    } catch (err) {
      setError('Mağaza yüklenirken hata oluştu');
      setLoading(false);
    }
  };

  const handleBuy = async (skinId, price) => {
    if (!user) {
      setError('Lütfen giriş yapın');
      return;
    }
    
    if (user.isGuest) {
      setError('Misafir kullanıcı skin satın alamaz');
      return;
    }

    if (user.gold < price) {
      setError('Yeterli altınınız yok');
      return;
    }

    setBuying(skinId);
    setError('');
    setSuccessMsg('');

    try {
      await axios.post(`${API_URL}/api/shop/buy`, {
        skin_id: skinId
      });
      
      setUserSkins([...userSkins, skinId]);
      updateGold(-price);
      setSuccessMsg('Skin başarıyla satın alındı!');
      setTimeout(() => setSuccessMsg(''), 3000);
    } catch (err) {
      setError(err.response?.data?.error || 'Satın alma başarısız');
    } finally {
      setBuying(null);
    }
  };

  const handleSelectSkin = async (skinId) => {
    if (!user) {
      setError('Lütfen giriş yapın');
      return;
    }
    try {
      await axios.put(`${API_URL}/api/user/skin`, {
        skin_id: skinId
      });
      updateSelectedSkin(skinId);
      setSuccessMsg('Skin seçildi!');
      setTimeout(() => setSuccessMsg(''), 2000);
    } catch (err) {
      console.error('Skin seçme hatası:', err);
      setError(err.response?.data?.error || 'Skin seçilemedi');
    }
  };

  const colorSkins = skins.filter(s => s.type === 'color');
  const flagSkins = skins.filter(s => s.type === 'flag');

  const renderSkinCard = (skin) => {
    const isOwned = userSkins.includes(skin.id);
    const isSelected = user?.selected_skin_id === skin.id;
    const isDefault = skin.price === 0;
    const canAfford = user && user.gold >= skin.price;

    const isAvailable = isDefault || isOwned;

    if (!isAvailable) return null;

    return (
      <div key={skin.id} className={`skin-card ${isSelected ? 'selected' : ''}`}>
        <div className="skin-preview">
          <div 
            className="snake-preview"
            style={{
              background: `linear-gradient(90deg, ${skin.head_color} 0%, ${skin.head_color} 20%, ${skin.body_color} 20%, ${skin.body_color} 100%)`
            }}
          >
            {skin.type === 'flag' && (
              <div className="flag-indicator">🏁</div>
            )}
          </div>
          {isSelected && <div className="selected-badge">Aktif</div>}
        </div>
        
        <div className="skin-info">
          <h3>{skin.name}</h3>
          {skin.type === 'flag' && (
            <p className="flag-info">
              Yem yedikçe bayrağa dönüşür
            </p>
          )}
        </div>

        <div className="skin-actions">
          <button 
            onClick={() => handleSelectSkin(skin.id)}
            className={`select-btn ${isSelected ? 'active' : ''}`}
            disabled={isSelected}
          >
            {isSelected ? 'Seçili' : 'Seç'}
          </button>
        </div>
      </div>
    );
  };

  const renderLockedSkinCard = (skin) => {
    const isOwned = userSkins.includes(skin.id);
    const canAfford = user && user.gold >= skin.price;

    if (isOwned || skin.price === 0) return null;

    return (
      <div key={skin.id} className="skin-card locked">
        <div className="skin-preview">
          <div className="snake-preview locked-preview">
            <span className="lock-icon">🔒</span>
          </div>
        </div>
        
        <div className="skin-info">
          <h3>{skin.name}</h3>
          <p className="price-info">💰 {skin.price} Altın</p>
        </div>

        <div className="skin-actions">
          <button 
            onClick={() => handleBuy(skin.id, skin.price)}
            className="buy-btn"
            disabled={buying === skin.id || !user || user.isGuest || !canAfford}
          >
            {buying === skin.id ? '...' : canAfford ? 'Satın Al' : 'Yetersiz'}
          </button>
        </div>
      </div>
    );
  };

  if (loading) {
    return <div className="shop-container loading">Yükleniyor...</div>;
  }

  const availableColorSkins = colorSkins.filter(s => s.price === 0 || userSkins.includes(s.id));
  const lockedColorSkins = colorSkins.filter(s => s.price > 0 && !userSkins.includes(s.id));
  const availableFlagSkins = flagSkins.filter(s => s.price === 0 || userSkins.includes(s.id));
  const lockedFlagSkins = flagSkins.filter(s => s.price > 0 && !userSkins.includes(s.id));

  return (
    <div className="shop-container">
      <div className="shop-header">
        <div className="shop-title">
          <h1>Mağaza</h1>
          <p className="shop-subtitle">Koleksiyonunu genişlet</p>
        </div>
        {!user?.isGuest && user && (
          <div className="your-gold">
            <span className="gold-icon">💰</span>
            <span className="gold-amount">{user.gold}</span>
            <span className="gold-label">Altın</span>
          </div>
        )}
      </div>

      {user?.isGuest && (
        <div className="guest-notice">
          <span>⚠️</span>
          <span>Misafir kullanıcı skin satın alamaz. Kayıt ol ve koleksiyonunu başlat!</span>
        </div>
      )}

      {error && <div className="error-message">{error}</div>}
      {successMsg && <div className="success-message">{successMsg}</div>}

      <div className="skins-section">
        <h2>Renkler</h2>
        <div className="skins-grid">
          {availableColorSkins.map(renderSkinCard)}
        </div>
        {lockedColorSkins.length > 0 && (
          <>
            <h3 className="locked-section-title">Kilitli Skins</h3>
            <div className="skins-grid locked-grid">
              {lockedColorSkins.map(renderLockedSkinCard)}
            </div>
          </>
        )}
      </div>

      <div className="skins-section">
        <h2>Bayraklar</h2>
        <p className="section-info">Yem yedikçe yılancın bayrağa dönüşür</p>
        <div className="skins-grid">
          {availableFlagSkins.map(renderSkinCard)}
        </div>
        {lockedFlagSkins.length > 0 && (
          <>
            <h3 className="locked-section-title">Kilitli Bayraklar</h3>
            <div className="skins-grid locked-grid">
              {lockedFlagSkins.map(renderLockedSkinCard)}
            </div>
          </>
        )}
      </div>
    </div>
  );
};

export default Shop;
