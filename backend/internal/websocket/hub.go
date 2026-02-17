package websocket

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"dashdine/internal/database"
	"dashdine/internal/game"
	"dashdine/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for now (configure for production)
	},
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

type Message struct {
	Type      string `json:"type"`
	Direction string `json:"direction,omitempty"`
	Mode      string `json:"mode,omitempty"`
	SkinID    int    `json:"skin_id,omitempty"`
}

type Client struct {
	ID       int
	Username string
	IsGuest  bool
	SkinID   int
	Conn     *websocket.Conn
	Hub      *Hub
	Game     *game.Game
	Send     chan []byte
}

type Hub struct {
	Clients    map[*Client]bool
	Games      map[string]*GameRoom
	Queue      []*Client
	Register   chan *Client
	Unregister chan *Client
	Broadcast  chan []byte
	Mutex      sync.RWMutex
	DB         *database.DB
}

type GameRoom struct {
	ID      string
	Game    *game.Game
	Clients map[int]*Client
}

func NewHub(db *database.DB) *Hub {
	return &Hub{
		Clients:    make(map[*Client]bool),
		Games:      make(map[string]*GameRoom),
		Queue:      make([]*Client, 0),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Broadcast:  make(chan []byte),
		DB:         db,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.Mutex.Lock()
			h.Clients[client] = true
			h.Mutex.Unlock()
			log.Printf("Client connected: %s (ID: %d)", client.Username, client.ID)

		case client := <-h.Unregister:
			h.Mutex.Lock()
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				close(client.Send)

				// Remove from queue if waiting
				for i, c := range h.Queue {
					if c == client {
						h.Queue = append(h.Queue[:i], h.Queue[i+1:]...)
						break
					}
				}

				// Handle game disconnection
				if client.Game != nil {
					h.handleDisconnection(client)
				}
			}
			h.Mutex.Unlock()
			log.Printf("Client disconnected: %s (ID: %d)", client.Username, client.ID)

		case message := <-h.Broadcast:
			h.Mutex.RLock()
			for client := range h.Clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(h.Clients, client)
				}
			}
			h.Mutex.RUnlock()
		}
	}
}

func (h *Hub) handleDisconnection(client *Client) {
	// Find game room
	for roomID, room := range h.Games {
		if _, exists := room.Clients[client.ID]; exists {
			// Mark snake as dead
			if snake, ok := room.Game.Snakes[client.ID]; ok {
				snake.IsDead = true
			}

			// Check if game should end
			room.Game.CheckWinner()

			// Notify other player
			for id, c := range room.Clients {
				if id != client.ID {
					msg, _ := json.Marshal(map[string]interface{}{
						"type":    "player_disconnected",
						"message": "Opponent disconnected",
					})
					c.Send <- msg
				}
			}

			// Clean up finished games
			if room.Game.Status == "finished" {
				h.saveGameResults(room)
				delete(h.Games, roomID)
			}

			break
		}
	}
}

func (h *Hub) HandleWebSocket(c *gin.Context) {
	userID := c.GetInt("userID")
	username := c.GetString("username")
	isGuest := c.GetBool("isGuest")

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	client := &Client{
		ID:       userID,
		Username: username,
		IsGuest:  isGuest,
		SkinID:   1, // Default gray
		Conn:     conn,
		Hub:      h,
		Send:     make(chan []byte, 256),
	}

	// Get user's selected skin
	if user, err := h.DB.GetUserByID(userID); err == nil && user != nil {
		client.SkinID = user.SelectedSkinID
	}

	h.Register <- client

	// Start goroutines for reading and writing
	go client.writePump()
	go client.readPump()
}

func (c *Client) readPump() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Recovered in readPump: %v", r)
		}
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("Error parsing message: %v", err)
			continue
		}

		c.handleMessage(&msg)
	}
}

func (c *Client) writePump() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Recovered in writePump: %v", r)
		}
	}()

	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			c.Conn.WriteMessage(websocket.TextMessage, message)

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) handleMessage(msg *Message) {
	switch msg.Type {
	case "join_queue":
		c.handleJoinQueue(msg.Mode)
	case "move":
		c.handleMove(msg.Direction)
	case "leave_game":
		c.handleLeaveGame()
	}
}

func (c *Client) handleJoinQueue(mode string) {
	c.Hub.Mutex.Lock()
	defer c.Hub.Mutex.Unlock()

	if mode == "single" {
		// Start single player game immediately
		c.startSinglePlayerGame()
	} else {
		// Add to queue for 1v1
		c.Hub.Queue = append(c.Hub.Queue, c)

		// Notify client they're in queue
		response, _ := json.Marshal(map[string]interface{}{
			"type":     "queue_status",
			"message":  "Waiting for opponent...",
			"position": len(c.Hub.Queue),
		})
		c.Send <- response

		// Try to match players
		c.Hub.tryMatchPlayers()
	}
}

func (c *Client) startSinglePlayerGame() {
	gameID := generateGameID()
	g := game.NewGame(gameID, c.ID, 0, true)

	room := &GameRoom{
		ID:      gameID,
		Game:    g,
		Clients: map[int]*Client{c.ID: c},
	}

	c.Hub.Games[gameID] = room
	c.Game = g

	// Set skin
	if snake, ok := g.Snakes[c.ID]; ok {
		snake.SkinID = c.SkinID
	}

	// Notify client
	response, _ := json.Marshal(map[string]interface{}{
		"type":      "match_found",
		"game_id":   gameID,
		"mode":      "single",
		"grid_size": game.SingleGridSize,
	})
	c.Send <- response

	// Start game loop and broadcast
	g.Start()
	go c.Hub.broadcastGameUpdates(room)
}

func (h *Hub) tryMatchPlayers() {
	for len(h.Queue) >= 2 {
		player1 := h.Queue[0]
		player2 := h.Queue[1]
		h.Queue = h.Queue[2:]

		player1Response, _ := json.Marshal(map[string]interface{}{
			"type":      "match_found",
			"game_id":   "pending",
			"mode":      "1v1",
			"opponent":  player2.Username,
			"grid_size": game.GridSize,
		})

		player2Response, _ := json.Marshal(map[string]interface{}{
			"type":      "match_found",
			"game_id":   "pending",
			"mode":      "1v1",
			"opponent":  player1.Username,
			"grid_size": game.GridSize,
		})

		p1Sent := false
		p2Sent := false

		for retry := 0; retry < 20; retry++ {
			if !p1Sent {
				select {
				case player1.Send <- player1Response:
					p1Sent = true
				default:
					time.Sleep(50 * time.Millisecond)
				}
			}
			if !p2Sent {
				select {
				case player2.Send <- player2Response:
					p2Sent = true
				default:
					time.Sleep(50 * time.Millisecond)
				}
			}
			if p1Sent && p2Sent {
				break
			}
		}

		if !p1Sent {
			log.Printf("Player 1 %s (ID:%d) failed to receive match_found", player1.Username, player1.ID)
		}
		if !p2Sent {
			log.Printf("Player 2 %s (ID:%d) failed to receive match_found", player2.Username, player2.ID)
		}

		if !p1Sent && !p2Sent {
			continue
		}

		if !p1Sent {
			h.Queue = append([]*Client{player2}, h.Queue...)
			continue
		}

		if !p2Sent {
			h.Queue = append([]*Client{player1}, h.Queue...)
			continue
		}

		time.Sleep(100 * time.Millisecond)

		gameID := generateGameID()
		g := game.NewGame(gameID, player1.ID, player2.ID, false)

		room := &GameRoom{
			ID:   gameID,
			Game: g,
			Clients: map[int]*Client{
				player1.ID: player1,
				player2.ID: player2,
			},
		}

		h.Games[gameID] = room
		player1.Game = g
		player2.Game = g

		if snake, ok := g.Snakes[player1.ID]; ok {
			snake.SkinID = player1.SkinID
		}
		if snake, ok := g.Snakes[player2.ID]; ok {
			snake.SkinID = player2.SkinID
		}

		g.Start()
		go h.broadcastGameUpdates(room)
		return
	}
}

func (c *Client) handleMove(direction string) {
	if c.Game == nil {
		return
	}

	var dir game.Direction
	switch direction {
	case "up":
		dir = game.Up
	case "down":
		dir = game.Down
	case "left":
		dir = game.Left
	case "right":
		dir = game.Right
	default:
		return
	}

	c.Game.ChangeDirection(c.ID, dir)
}

func (c *Client) handleLeaveGame() {
	if c.Game != nil {
		c.Hub.handleDisconnection(c)
		c.Game = nil
	}
}

func (h *Hub) broadcastGameUpdates(room *GameRoom) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Recovered in broadcastGameUpdates: %v", r)
		}
	}()

	for state := range room.Game.Broadcast {
		data, err := json.Marshal(state)
		if err != nil {
			continue
		}

		h.Mutex.RLock()
		clients := make([]*Client, 0, len(room.Clients))
		for _, client := range room.Clients {
			clients = append(clients, client)
		}
		h.Mutex.RUnlock()

		for _, client := range clients {
			select {
			case client.Send <- data:
			default:
				log.Printf("Client %d channel full, skipping", client.ID)
			}
		}

		if room.Game.Status == "finished" {
			h.saveGameResults(room)

			h.Mutex.RLock()
			for playerID, client := range room.Clients {
				snake, ok := room.Game.Snakes[playerID]
				if !ok {
					continue
				}
				isWinner := room.Game.WinnerID != nil && *room.Game.WinnerID == playerID

				finalState := map[string]interface{}{
					"type":      "game_end",
					"winner":    room.Game.WinnerID,
					"snakes":    room.Game.Snakes,
					"score":     snake.Score,
					"gold":      snake.Gold,
					"is_winner": isWinner,
				}

				finalData, _ := json.Marshal(finalState)
				select {
				case client.Send <- finalData:
				default:
					log.Printf("Client %d channel full during game_end", client.ID)
				}
			}
			h.Mutex.RUnlock()

			h.Mutex.Lock()
			delete(h.Games, room.ID)
			h.Mutex.Unlock()
			return
		}
	}
}

func (h *Hub) saveGameResults(room *GameRoom) {
	// Calculate duration
	duration := 0
	if room.Game.EndTime != nil {
		duration = int(room.Game.EndTime.Sub(room.Game.StartTime).Seconds())
	}

	// Prepare game record
	g := &models.Game{
		ID:              room.Game.ID,
		Player1ID:       &room.Game.Player1ID,
		Player2ID:       &room.Game.Player2ID,
		WinnerID:        room.Game.WinnerID,
		DurationSeconds: &duration,
	}

	// Get scores and gold
	if snake, ok := room.Game.Snakes[room.Game.Player1ID]; ok {
		g.Player1Score = snake.Score
		g.GoldEarnedP1 = snake.Gold

		// Update gold for non-guest players
		if client, exists := room.Clients[room.Game.Player1ID]; exists && !client.IsGuest && snake.Gold > 0 {
			h.DB.AddGold(room.Game.Player1ID, snake.Gold)
		}
	}

	if snake, ok := room.Game.Snakes[room.Game.Player2ID]; ok {
		g.Player2Score = snake.Score
		g.GoldEarnedP2 = snake.Gold

		// Update gold for non-guest players
		if client, exists := room.Clients[room.Game.Player2ID]; exists && !client.IsGuest && snake.Gold > 0 {
			h.DB.AddGold(room.Game.Player2ID, snake.Gold)
		}
	}

	// Save to database
	h.DB.SaveGame(g)

	// Refresh leaderboard
	h.DB.RefreshLeaderboard()
}

func generateGameID() string {
	return fmt.Sprintf("game_%d", time.Now().UnixNano())
}
