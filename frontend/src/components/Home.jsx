import React from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';
import './Home.css';

const Home = () => {
  const navigate = useNavigate();
  const { user } = useAuth();

  return (
    <div className="home">
      <div className="hero">
        <h1>Dash Dine</h1>
        <p className="subtitle">Yılanların efsanevi savaşına katıl, rekorlarını kır!</p>
        
        {user?.isGuest && (
          <div className="guest-warning">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
              <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/>
              <line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/>
            </svg>
            <span>Misafir kullanıcı altın kazanamaz — Kayıt ol ve kazanmaya başla!</span>
          </div>
        )}
      </div>

      <div className="game-modes">
        <div className="mode-card" onClick={() => navigate('/game/single')}>
          <span className="mode-icon">🎮</span>
          <h2>Tek Oyunculu</h2>
          <p className="description">25x25 haritada kendi rekorunu kır</p>
          <ul>
            <li>Kendi kendine pratik yap</li>
            <li>Her yemde +1 altın kazan</li>
            <li>Skorunu lider tablosuna taşı</li>
          </ul>
          <button className="play-btn">Oyna</button>
        </div>

        <div className="mode-card online" onClick={() => navigate('/game/multi')}>
          <span className="mode-icon">⚔️</span>
          <h2>1v1 Online</h2>
          <p className="description">35x35 haritada rakibini yen</p>
          <ul>
            <li>Gerçek oyunculara karşı oyna</li>
            <li>Kazanana +5 altın bonus</li>
            <li>Harita küçülürken hayatta kal</li>
          </ul>
          <button className="play-btn online-btn">Oyuna Katıl</button>
        </div>
      </div>

      <div className="how-to-play">
        <h3>Nasıl Oynanır?</h3>
        <div className="controls">
          <div className="control">
            <span className="keys">WASD</span>
            <span>veya</span>
            <span className="keys">Yön Tuşları</span>
          </div>
          <p>Yılanını hareket ettir ve yemleri topla!</p>
        </div>
        <div className="rules">
          <div className="rule">
            <span className="icon">✅</span>
            <p>Gövdeye çarpma güvenli — her iki yılan da yaşar</p>
          </div>
          <div className="rule">
            <span className="icon">❌</span>
            <p>Kafa duvara veya başka yılana çarparsa ölür</p>
          </div>
        </div>
      </div>
    </div>
  );
};

export default Home;
