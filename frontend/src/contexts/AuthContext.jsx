import React, { createContext, useState, useContext, useEffect } from 'react';
import axios from 'axios';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

const AuthContext = createContext(null);

export const AuthProvider = ({ children }) => {
  const [user, setUser] = useState(null);
  const [token, setToken] = useState(localStorage.getItem('token'));
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (token) {
      axios.defaults.headers.common['Authorization'] = `Bearer ${token}`;
      fetchProfile();
    } else {
      setLoading(false);
    }
  }, [token]);

  const fetchProfile = async () => {
    try {
      const response = await axios.get(`${API_URL}/api/user/profile`);
      setUser(response.data);
    } catch (error) {
      logout();
    } finally {
      setLoading(false);
    }
  };

  const login = async (usernameOrEmail, password) => {
    try {
      const response = await axios.post(`${API_URL}/api/auth/login`, {
        username_or_email: usernameOrEmail,
        password
      });
      
      const { token, user } = response.data;
      localStorage.setItem('token', token);
      setToken(token);
      setUser(user);
      axios.defaults.headers.common['Authorization'] = `Bearer ${token}`;
      return { success: true };
    } catch (error) {
      return { 
        success: false, 
        error: error.response?.data?.error || 'Giriş başarısız' 
      };
    }
  };

  const register = async (username, email, password) => {
    try {
      const response = await axios.post(`${API_URL}/api/auth/register`, {
        username,
        email,
        password
      });
      
      const { token, user } = response.data;
      localStorage.setItem('token', token);
      setToken(token);
      setUser(user);
      axios.defaults.headers.common['Authorization'] = `Bearer ${token}`;
      return { success: true };
    } catch (error) {
      return { 
        success: false, 
        error: error.response?.data?.error || 'Kayıt başarısız' 
      };
    }
  };

  const guestLogin = async (username) => {
    try {
      const response = await axios.post(`${API_URL}/api/auth/guest`, {
        username
      });
      
      const { token, user, message } = response.data;
      localStorage.setItem('token', token);
      setToken(token);
      setUser({ ...user, isGuest: true });
      axios.defaults.headers.common['Authorization'] = `Bearer ${token}`;
      return { success: true, message };
    } catch (error) {
      return { 
        success: false, 
        error: error.response?.data?.error || 'Misafir girişi başarısız' 
      };
    }
  };

  const logout = () => {
    localStorage.removeItem('token');
    setToken(null);
    setUser(null);
    delete axios.defaults.headers.common['Authorization'];
  };

  const updateGold = (amount) => {
    if (user && !user.isGuest) {
      setUser({ ...user, gold: user.gold + amount });
    }
  };

  const updateSelectedSkin = (skinId) => {
    if (user) {
      setUser({ ...user, selected_skin_id: skinId });
    }
  };

  const value = {
    user,
    token,
    login,
    register,
    guestLogin,
    logout,
    loading,
    updateGold,
    updateSelectedSkin,
    isAuthenticated: !!user
  };

  return (
    <AuthContext.Provider value={value}>
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within AuthProvider');
  }
  return context;
};