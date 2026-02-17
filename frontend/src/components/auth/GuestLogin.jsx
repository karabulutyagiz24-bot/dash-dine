import React, { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useAuth } from '../../contexts/AuthContext';
import './Auth.css';

const GuestLogin = () => {
  const [username, setUsername] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const { guestLogin } = useAuth();
  const navigate = useNavigate();

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    const result = await guestLogin(username);
    
    if (result.success) {
      navigate('/');
    } else {
      setError(result.error);
    }
    
    setLoading(false);
  };

  return (
    <div className="auth-container">
      <div className="auth-box">
        <h2>Misafir Girişi</h2>
        <p className="auth-subtitle">Hızlıca oyuna katıl, deneyimle</p>
        
        <div className="guest-info">
          <div className="info-box warning">
            <h4>Bilmen Gerekenler</h4>
            <ul>
              <li>Altın kazanamazsın</li>
              <li>Sıralamada gözükmezsin</li>
              <li>Skin satın alamazsın</li>
              <li>Tüm oyun modlarını oynayabilirsin</li>
            </ul>
            <p className="suggestion">
              Tüm özelliklere erişmek için <Link to="/register">hesap oluştur</Link>
            </p>
          </div>
        </div>

        {error && <div className="error-message">{error}</div>}
        
        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label>Kullanıcı Adı</label>
            <input
              type="text"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              required
              placeholder="Misafir adın"
              minLength="3"
              maxLength="32"
              autoComplete="nickname"
            />
          </div>

          <button type="submit" className="auth-btn guest-btn" disabled={loading}>
            {loading ? 'Giriş yapılıyor...' : 'Misafir Olarak Başla'}
          </button>
        </form>

        <div className="auth-links">
          <p>Hesabın var mı? <Link to="/login">Giriş Yap</Link></p>
          <p>Tüm özellikler için <Link to="/register">Kayıt Ol</Link></p>
        </div>
      </div>
    </div>
  );
};

export default GuestLogin;
