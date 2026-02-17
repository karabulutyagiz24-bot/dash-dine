import React, { useEffect, useState } from 'react';
import axios from 'axios';
import './Leaderboard.css';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

const Leaderboard = () => {
  const [leaderboard, setLeaderboard] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    fetchLeaderboard();
    
    // Refresh every 30 seconds
    const interval = setInterval(fetchLeaderboard, 30000);
    return () => clearInterval(interval);
  }, []);

  const fetchLeaderboard = async () => {
    try {
      const response = await axios.get(`${API_URL}/api/leaderboard`);
      setLeaderboard(response.data);
      setLoading(false);
    } catch (err) {
      setError('Sıralama yüklenirken hata oluştu');
      setLoading(false);
    }
  };

  const getRankIcon = (rank) => {
    switch (rank) {
      case 1: return '🥇';
      case 2: return '🥈';
      case 3: return '🥉';
      default: return rank;
    }
  };

  const getRankClass = (rank) => {
    if (rank === 1) return 'rank-1';
    if (rank === 2) return 'rank-2';
    if (rank === 3) return 'rank-3';
    return '';
  };

  if (loading) {
    return <div className="leaderboard-container loading">Yükleniyor...</div>;
  }

  if (error) {
    return <div className="leaderboard-container error">{error}</div>;
  }

  return (
    <div className="leaderboard-container">
      <div className="leaderboard-header">
        <h1>🏆 Sıralama</h1>
        <p>İlk 100 Oyuncu</p>
      </div>

      <div className="leaderboard-table">
        <div className="table-header">
          <span className="rank">Sıra</span>
          <span className="player">Oyuncu</span>
          <span className="gold">Altın</span>
        </div>

        <div className="table-body">
          {leaderboard.map((entry) => (
            <div key={entry.id} className={`table-row ${getRankClass(entry.rank)}`}>
              <span className="rank">{getRankIcon(entry.rank)}</span>
              <span className="player">
                {entry.rank <= 3 && <span className="crown">👑</span>}
                {entry.username}
              </span>
              <span className="gold">
                <span className="gold-icon">💰</span>
                {entry.gold.toLocaleString()}
              </span>
            </div>
          ))}
        </div>
      </div>

      {leaderboard.length === 0 && (
        <div className="empty-state">
          <p>Henüz sıralamada oyuncu yok</p>
        </div>
      )}
    </div>
  );
};

export default Leaderboard;