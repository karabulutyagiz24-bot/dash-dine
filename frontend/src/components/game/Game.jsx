import React, { useEffect, useRef, useState, useCallback } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useAuth } from '../../contexts/AuthContext';
import './Game.css';

const SKIN_COLORS = {
  1: { body: '#808080', head: '#A9A9A9' },
  2: { body: '#FF4500', head: '#FFD700' },
  3: { body: '#1E90FF', head: '#00CED1' },
  4: { body: '#228B22', head: '#32CD32' },
  5: { body: '#800080', head: '#DA70D6' },
  6: { body: '#191970', head: '#4169E1' },
  7: { body: '#FF6347', head: '#FFA500' },
  8: { body: '#E30A17', head: '#FFFFFF' },
  9: { body: '#B22234', head: '#3C3B6E' },
  10: { body: '#000000', head: '#DD0000' },
  11: { body: '#BC002D', head: '#FFFFFF' },
  12: { body: '#012169', head: '#FFFFFF' },
  13: { body: '#0055A4', head: '#FFFFFF' },
  14: { body: '#009246', head: '#FFFFFF' },
  15: { body: '#009739', head: '#FEDD00' },
  16: { body: '#FF0000', head: '#FFFFFF' },
  17: { body: '#0047A0', head: '#FFFFFF' },
};

const Game = () => {
  const { mode } = useParams();
  const navigate = useNavigate();
  const { user, token, updateGold } = useAuth();
  
  const canvasRef = useRef(null);
  const wsRef = useRef(null);
  const gameStateRef = useRef(null);
  const containerRef = useRef(null);
  const [gameState, setGameState] = useState('waiting');
  const [message, setMessage] = useState('');
  const [scores, setScores] = useState({});
  const [winner, setWinner] = useState(null);
  const [goldEarned, setGoldEarned] = useState(0);
  const [opponent, setOpponent] = useState('');
  const [timeLeft, setTimeLeft] = useState(300);
  const [isFullscreen, setIsFullscreen] = useState(false);
  const [finalScore, setFinalScore] = useState(0);
  const [currentScore, setCurrentScore] = useState(0);
  const [currentGold, setCurrentGold] = useState(0);

  const isSingle = mode === 'single';
  const CELL_SIZE = isSingle ? 20 : 12;

  useEffect(() => {
    if (wsRef.current?.readyState === WebSocket.OPEN || wsRef.current?.readyState === WebSocket.CONNECTING) {
      return;
    }
    
    const API_URL = import.meta.env.VITE_API_URL || 'ws://localhost:8080';
    const wsUrl = API_URL.replace(/^http/, 'ws');
    
    const ws = new WebSocket(`${wsUrl}/ws/game?token=${token}`);
    wsRef.current = ws;

    ws.onopen = () => {
      console.log('WebSocket connected');
      ws.send(JSON.stringify({
        type: 'join_queue',
        mode: isSingle ? 'single' : 'multi'
      }));
      setMessage(isSingle ? 'Oyun başlıyor...' : 'Rakip aranıyor...');
    };

    ws.onmessage = (event) => {
      const data = JSON.parse(event.data);
      console.log('WS Message:', data.type, data);
      handleMessage(data);
    };

    ws.onerror = (error) => {
      console.error('WebSocket error:', error);
      setMessage('Bağlantı hatası');
    };

    ws.onclose = () => {
      console.log('WebSocket closed');
    };

    const handleKeyDown = (e) => {
      if (gameStateRef.current !== 'playing') return;
      
      const keyMap = {
        'ArrowUp': 'up', 'w': 'up', 'W': 'up',
        'ArrowDown': 'down', 's': 'down', 'S': 'down',
        'ArrowLeft': 'left', 'a': 'left', 'A': 'left',
        'ArrowRight': 'right', 'd': 'right', 'D': 'right'
      };

      const direction = keyMap[e.key];
      if (direction && wsRef.current?.readyState === WebSocket.OPEN) {
        e.preventDefault();
        wsRef.current.send(JSON.stringify({
          type: 'move',
          direction: direction
        }));
      }
    };

    window.addEventListener('keydown', handleKeyDown);

    return () => {
      window.removeEventListener('keydown', handleKeyDown);
      if (wsRef.current) {
        wsRef.current.close();
      }
    };
  }, [mode, token]);

  const toggleFullscreen = useCallback(() => {
    if (!containerRef.current) return;

    if (!document.fullscreenElement) {
      containerRef.current.requestFullscreen().then(() => {
        setIsFullscreen(true);
      }).catch(err => {
        console.error('Fullscreen error:', err);
      });
    } else {
      document.exitFullscreen().then(() => {
        setIsFullscreen(false);
      });
    }
  }, []);

  useEffect(() => {
    const handleFullscreenChange = () => {
      setIsFullscreen(!!document.fullscreenElement);
    };

    document.addEventListener('fullscreenchange', handleFullscreenChange);
    return () => {
      document.removeEventListener('fullscreenchange', handleFullscreenChange);
    };
  }, []);

  const findPlayerSnake = (snakes, userId) => {
    if (!snakes || !userId) return null;
    const userIdNum = parseInt(userId);
    for (const key of Object.keys(snakes)) {
      if (parseInt(key) === userIdNum || key === String(userId)) {
        return snakes[key];
      }
    }
    return null;
  };

  const handleMessage = useCallback((data) => {
    switch (data.type) {
      case 'queue_status':
        setMessage(data.message);
        break;
        
      case 'match_found':
        setGameState('playing');
        gameStateRef.current = 'playing';
        setMessage(isSingle ? 'Tek oyunculu mod' : `Rakip: ${data.opponent}`);
        if (data.opponent) setOpponent(data.opponent);
        break;
        
      case 'game_state':
        gameStateRef.current = 'playing';
        updateGameCanvas(data);
        setTimeLeft(data.time_left || 300);
        
        const playerSnake = findPlayerSnake(data.snakes, user?.id);
        if (playerSnake) {
          setCurrentScore(playerSnake.score || 0);
          setCurrentGold(playerSnake.gold || 0);
        }
        break;
        
      case 'game_end':
        gameStateRef.current = 'finished';
        setGameState('finished');
        handleGameEnd(data);
        break;
        
      case 'player_disconnected':
        setMessage(data.message);
        break;
    }
  }, [isSingle, user?.id]);

  const updateGameCanvas = (data) => {
    const canvas = canvasRef.current;
    if (!canvas) return;

    const ctx = canvas.getContext('2d');
    const gridSize = data.grid_size;
    const offsetX = data.offset_x || 0;
    const offsetY = data.offset_y || 0;
    const currentSize = gridSize - (offsetX * 2);
    
    const maxWidth = Math.min(window.innerWidth - 60, window.innerHeight - 200);
    const dynamicCellSize = Math.floor(maxWidth / gridSize);
    const cellSize = Math.max(8, Math.min(CELL_SIZE, dynamicCellSize));
    
    canvas.width = gridSize * cellSize;
    canvas.height = gridSize * cellSize;

    ctx.fillStyle = '#0a0a0f';
    ctx.fillRect(0, 0, canvas.width, canvas.height);

    ctx.strokeStyle = 'rgba(78, 205, 196, 0.2)';
    ctx.lineWidth = 1;
    for (let i = 0; i <= gridSize; i++) {
      ctx.beginPath();
      ctx.moveTo(i * cellSize, 0);
      ctx.lineTo(i * cellSize, canvas.height);
      ctx.stroke();
      ctx.beginPath();
      ctx.moveTo(0, i * cellSize);
      ctx.lineTo(canvas.width, i * cellSize);
      ctx.stroke();
    }

    ctx.strokeStyle = '#4ecdc4';
    ctx.lineWidth = 3;
    ctx.strokeRect(
      offsetX * cellSize,
      offsetY * cellSize,
      currentSize * cellSize,
      currentSize * cellSize
    );

    if (offsetX > 0) {
      ctx.fillStyle = 'rgba(255, 71, 87, 0.15)';
      ctx.fillRect(0, 0, canvas.width, offsetY * cellSize);
      ctx.fillRect(0, (gridSize - offsetY) * cellSize, canvas.width, offsetY * cellSize);
      ctx.fillRect(0, offsetY * cellSize, offsetX * cellSize, currentSize * cellSize);
      ctx.fillRect((gridSize - offsetX) * cellSize, offsetY * cellSize, offsetX * cellSize, currentSize * cellSize);
    }

    ctx.fillStyle = '#ffd700';
    data.foods.forEach(food => {
      ctx.beginPath();
      ctx.arc(
        food.position.x * cellSize + cellSize / 2,
        food.position.y * cellSize + cellSize / 2,
        cellSize / 2 - 2,
        0,
        Math.PI * 2
      );
      ctx.fill();
      
      ctx.shadowColor = '#ffd700';
      ctx.shadowBlur = 10;
      ctx.fill();
      ctx.shadowBlur = 0;
    });

    Object.values(data.snakes).forEach((snake) => {
      const isPlayer = parseInt(snake.id) === parseInt(user?.id);
      
      let bodyColor, headColor;
      if (SKIN_COLORS[snake.skin_id]) {
        bodyColor = SKIN_COLORS[snake.skin_id].body;
        headColor = SKIN_COLORS[snake.skin_id].head;
      } else {
        bodyColor = isPlayer ? '#4ecdc4' : '#ff6b6b';
        headColor = isPlayer ? '#5dd5cc' : '#ff7c7c';
      }
      
      snake.body.forEach((segment, segIndex) => {
        const isHead = segIndex === 0;
        ctx.fillStyle = isHead ? headColor : bodyColor;
        
        if (isHead) {
          ctx.shadowColor = headColor;
          ctx.shadowBlur = 8;
        }
        
        ctx.beginPath();
        ctx.roundRect(
          segment.x * cellSize + 1,
          segment.y * cellSize + 1,
          cellSize - 2,
          cellSize - 2,
          isHead ? 5 : 3
        );
        ctx.fill();
        ctx.shadowBlur = 0;
      });
    });

    const newScores = {};
    Object.entries(data.snakes).forEach(([id, snake]) => {
      newScores[id] = {
        score: snake.score,
        gold: snake.gold,
        isDead: snake.is_dead
      };
    });
    setScores(newScores);
  };

  const handleGameEnd = (data) => {
    console.log('Game end data:', data);
    
    gameStateRef.current = 'finished';
    setGameState('finished');
    setWinner(data.is_winner || false);
    
    const newScores = {};
    Object.entries(data.snakes).forEach(([id, snake]) => {
      newScores[id] = {
        score: snake.score,
        gold: snake.gold,
        isDead: snake.is_dead
      };
    });
    setScores(newScores);
    
    const score = data.score || 0;
    const gold = data.gold || 0;
    
    setFinalScore(score);
    setGoldEarned(gold);
    
    if (!user?.isGuest && gold > 0) {
      updateGold(gold);
    }
  };

  const formatTime = (seconds) => {
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    return `${mins}:${secs.toString().padStart(2, '0')}`;
  };

  const handlePlayAgain = () => {
    navigate('/');
    setTimeout(() => {
      navigate(`/game/${mode}`);
    }, 100);
  };

  return (
    <div ref={containerRef} className={`game-container ${isFullscreen ? 'fullscreen' : ''}`}>
      <div className="game-header">
        <div className="game-info">
          <span className="mode-badge">{isSingle ? 'Tek Oyunculu' : '1v1 Online'}</span>
          <span className="timer">⏱️ {formatTime(timeLeft)}</span>
        </div>
        <div className="game-controls">
          <button onClick={toggleFullscreen} className="fullscreen-btn">
            {isFullscreen ? '↙ Çık' : '↗ Tam Ekran'}
          </button>
        </div>
        <div className="scores">
          {Object.entries(scores).map(([id, scoreData]) => (
            <div key={id} className={`score ${scoreData.isDead ? 'dead' : ''} ${parseInt(id) === parseInt(user?.id) ? 'you' : 'opponent'}`}>
              <span className="player-name">
                {parseInt(id) === parseInt(user?.id) ? 'Siz' : opponent || 'Rakip'}
              </span>
              <span className="score-value">{scoreData.score}</span>
              <span className="gold-value">💰 {scoreData.gold || 0}</span>
            </div>
          ))}
        </div>
      </div>

      {message && gameState === 'waiting' && (
        <div className="game-message">{message}</div>
      )}

      <div className="canvas-container">
        <canvas ref={canvasRef} className="game-canvas" />
      </div>

      <div className="controls-info">
        <p>Hareket: <span className="keys">WASD</span> veya <span className="keys">Yön Tuşları</span></p>
      </div>

      {gameState === 'finished' && (
        <div className="game-over-modal">
          <div className="game-over-content">
            <div className="result-icon">{winner ? '🎉' : '💀'}</div>
            <h2>{winner ? 'Kazandın!' : 'Oyun Bitti'}</h2>
            <div className="stats">
              <div className="stat-item">
                <span className="stat-label">Skor</span>
                <span className="stat-value">{finalScore}</span>
              </div>
              {user?.isGuest ? (
                <p className="guest-notice">Misafir kullanıcı altın kazanamaz</p>
              ) : (
                <div className="stat-item gold">
                  <span className="stat-label">Kazanılan</span>
                  <span className="stat-value">+{goldEarned} 💰</span>
                </div>
              )}
            </div>
            <div className="game-over-buttons">
              <button onClick={handlePlayAgain} className="play-again-btn">
                Tekrar Oyna
              </button>
              <button onClick={() => navigate('/')} className="home-btn">
                Ana Sayfa
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default Game;
