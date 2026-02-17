import React from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';
import './Navbar.css';

const Navbar = () => {
  const { user, logout } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();

  const handleLogout = () => {
    logout();
    navigate('/login');
  };

  const isActive = (path) => location.pathname === path;

  return (
    <nav className="navbar">
      <div className="nav-brand">
        <Link to="/">Dash Dine</Link>
      </div>
      <div className="nav-links">
        <Link to="/" className={`nav-link ${isActive('/') ? 'active' : ''}`}>
          Ana Sayfa
        </Link>
        <Link to="/leaderboard" className={`nav-link ${isActive('/leaderboard') ? 'active' : ''}`}>
          Sıralama
        </Link>
        <Link to="/shop" className={`nav-link ${isActive('/shop') ? 'active' : ''}`}>
          Mağaza
        </Link>
      </div>
      <div className="nav-user">
        {user && (
          <>
            <div className="user-info">
              <span className="username">{user.username}</span>
              {!user.isGuest && (
                <span className="gold">💰 {user.gold}</span>
              )}
              {user.isGuest && <span className="guest-badge">Misafir</span>}
            </div>
            <button onClick={handleLogout} className="logout-btn">
              Çıkış
            </button>
          </>
        )}
      </div>
    </nav>
  );
};

export default Navbar;
