package game

import (
	"math/rand"
	"time"
)

const (
	GridSize       = 35
	SingleGridSize = 25
	CellSize       = 10
	InitialLength  = 3
	TickRate       = 100 * time.Millisecond
	ShrinkInterval = 30 * time.Second
	MaxGameTime    = 5 * time.Minute
)

type Direction string

const (
	Up    Direction = "up"
	Down  Direction = "down"
	Left  Direction = "left"
	Right Direction = "right"
)

type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type Snake struct {
	ID        int        `json:"id"`
	Body      []Position `json:"body"`
	Direction Direction  `json:"direction"`
	Score     int        `json:"score"`
	Gold      int        `json:"gold"`
	IsDead    bool       `json:"is_dead"`
	SkinID    int        `json:"skin_id"`
}

type Food struct {
	Position Position `json:"position"`
	Value    int      `json:"value"`
}

type Game struct {
	ID             string          `json:"id"`
	Player1ID      int             `json:"player1_id"`
	Player2ID      int             `json:"player2_id"`
	Snakes         map[int]*Snake  `json:"snakes"`
	Foods          []Food          `json:"foods"`
	GridSize       int             `json:"grid_size"`
	CurrentSize    int             `json:"current_size"`
	OffsetX        int             `json:"offset_x"`
	OffsetY        int             `json:"offset_y"`
	Status         string          `json:"status"`
	WinnerID       *int            `json:"winner_id"`
	StartTime      time.Time       `json:"start_time"`
	EndTime        *time.Time      `json:"end_time"`
	Broadcast      chan *GameState `json:"-"`
	IsSinglePlayer bool            `json:"is_single_player"`
}

type GameState struct {
	Type     string         `json:"type"`
	Snakes   map[int]*Snake `json:"snakes"`
	Foods    []Food         `json:"foods"`
	GridSize int            `json:"grid_size"`
	OffsetX  int            `json:"offset_x"`
	OffsetY  int            `json:"offset_y"`
	TimeLeft int            `json:"time_left"`
	Message  string         `json:"message,omitempty"`
	PlayerID int            `json:"player_id,omitempty"`
	Gold     int            `json:"gold,omitempty"`
}

func NewGame(gameID string, player1ID, player2ID int, isSinglePlayer bool) *Game {
	gridSize := GridSize
	if isSinglePlayer {
		gridSize = SingleGridSize
	}

	game := &Game{
		ID:             gameID,
		Player1ID:      player1ID,
		Player2ID:      player2ID,
		Snakes:         make(map[int]*Snake),
		Foods:          make([]Food, 0),
		GridSize:       gridSize,
		CurrentSize:    gridSize,
		OffsetX:        0,
		OffsetY:        0,
		Status:         "waiting",
		Broadcast:      make(chan *GameState, 100),
		IsSinglePlayer: isSinglePlayer,
	}

	centerX := gridSize / 2
	centerY := gridSize / 2

	if isSinglePlayer {
		game.Snakes[player1ID] = &Snake{
			ID:        player1ID,
			Body:      generateInitialSnake(centerX, centerY, Right),
			Direction: Right,
			Score:     0,
			Gold:      0,
			IsDead:    false,
		}
	} else {
		game.Snakes[player1ID] = &Snake{
			ID:        player1ID,
			Body:      generateInitialSnake(8, centerY, Right),
			Direction: Right,
			Score:     0,
			Gold:      0,
			IsDead:    false,
		}

		game.Snakes[player2ID] = &Snake{
			ID:        player2ID,
			Body:      generateInitialSnake(gridSize-9, centerY, Left),
			Direction: Left,
			Score:     0,
			Gold:      0,
			IsDead:    false,
		}
	}

	game.spawnFoods(3)

	return game
}

func generateInitialSnake(startX, startY int, dir Direction) []Position {
	body := make([]Position, InitialLength)
	for i := 0; i < InitialLength; i++ {
		switch dir {
		case Right:
			body[i] = Position{X: startX - i, Y: startY}
		case Left:
			body[i] = Position{X: startX + i, Y: startY}
		case Up:
			body[i] = Position{X: startX, Y: startY + i}
		case Down:
			body[i] = Position{X: startX, Y: startY - i}
		}
	}
	return body
}

func (g *Game) Start() {
	g.Status = "playing"
	g.StartTime = time.Now()

	ticker := time.NewTicker(TickRate)
	gameEndTimer := time.NewTimer(MaxGameTime)

	var shrinkTicker *time.Ticker
	var shrinkTickerC <-chan time.Time

	if !g.IsSinglePlayer {
		shrinkTicker = time.NewTicker(ShrinkInterval)
		shrinkTickerC = shrinkTicker.C
	}

	go func() {
		for {
			select {
			case <-ticker.C:
				if g.Status != "playing" {
					ticker.Stop()
					if shrinkTicker != nil {
						shrinkTicker.Stop()
					}
					g.broadcastState()
					close(g.Broadcast)
					return
				}
				g.update()
				g.broadcastState()

			case <-shrinkTickerC:
				if !g.IsSinglePlayer && g.Status == "playing" {
					g.shrinkArena()
				}

			case <-gameEndTimer.C:
				if g.Status == "playing" {
					g.endGameByTime()
					g.broadcastState()
				}
				ticker.Stop()
				if shrinkTicker != nil {
					shrinkTicker.Stop()
				}
				close(g.Broadcast)
				return
			}
		}
	}()
}

func (g *Game) update() {
	for _, snake := range g.Snakes {
		if snake.IsDead {
			continue
		}

		head := snake.Body[0]
		newHead := head

		switch snake.Direction {
		case Up:
			newHead.Y--
		case Down:
			newHead.Y++
		case Left:
			newHead.X--
		case Right:
			newHead.X++
		}

		if newHead.X < g.OffsetX || newHead.X >= g.OffsetX+g.CurrentSize ||
			newHead.Y < g.OffsetY || newHead.Y >= g.OffsetY+g.CurrentSize {
			snake.IsDead = true
			g.CheckWinner()
			continue
		}

		for i, pos := range snake.Body {
			if i == 0 {
				continue
			}
			if pos.X == newHead.X && pos.Y == newHead.Y {
				snake.IsDead = true
				g.CheckWinner()
				break
			}
		}

		if snake.IsDead {
			continue
		}

		for otherID, otherSnake := range g.Snakes {
			if otherID == snake.ID || otherSnake.IsDead {
				continue
			}

			if otherSnake.Body[0].X == newHead.X && otherSnake.Body[0].Y == newHead.Y {
				snake.IsDead = true
				otherSnake.IsDead = true
				g.CheckWinner()
				continue
			}

			for _, pos := range otherSnake.Body {
				if pos.X == newHead.X && pos.Y == newHead.Y {
					snake.IsDead = true
					g.CheckWinner()
					break
				}
			}
		}

		if snake.IsDead {
			continue
		}

		snake.Body = append([]Position{newHead}, snake.Body...)

		ateFood := false
		for i, food := range g.Foods {
			if food.Position.X == newHead.X && food.Position.Y == newHead.Y {
				snake.Score++
				snake.Gold++
				ateFood = true

				g.Foods = append(g.Foods[:i], g.Foods[i+1:]...)
				g.spawnFoods(1)
				break
			}
		}

		if !ateFood {
			snake.Body = snake.Body[:len(snake.Body)-1]
		}
	}
}

func (g *Game) shrinkArena() {
	if g.IsSinglePlayer {
		return
	}

	if g.CurrentSize > 15 {
		g.CurrentSize -= 2
		g.OffsetX++
		g.OffsetY++

		for _, snake := range g.Snakes {
			if snake.IsDead {
				continue
			}
			head := snake.Body[0]
			if head.X < g.OffsetX || head.X >= g.OffsetX+g.CurrentSize ||
				head.Y < g.OffsetY || head.Y >= g.OffsetY+g.CurrentSize {
				snake.IsDead = true
			}
		}
		g.CheckWinner()
	}
}

func (g *Game) CheckWinner() {
	aliveCount := 0
	var lastAlive *Snake

	for _, snake := range g.Snakes {
		if !snake.IsDead {
			aliveCount++
			lastAlive = snake
		}
	}

	if g.IsSinglePlayer {
		if aliveCount == 0 && len(g.Snakes) > 0 {
			g.Status = "finished"
			now := time.Now()
			g.EndTime = &now
		}
		return
	}

	if aliveCount <= 1 {
		g.Status = "finished"
		now := time.Now()
		g.EndTime = &now
		if lastAlive != nil {
			winnerID := lastAlive.ID
			g.WinnerID = &winnerID
			lastAlive.Gold += 5
		}
	}
}

func (g *Game) endGameByTime() {
	var maxLength int
	var winnerID *int

	for id, snake := range g.Snakes {
		if !snake.IsDead && len(snake.Body) > maxLength {
			maxLength = len(snake.Body)
			winnerID = &id
		}
	}

	g.Status = "finished"
	now := time.Now()
	g.EndTime = &now
	g.WinnerID = winnerID

	if winnerID != nil {
		g.Snakes[*winnerID].Gold += 5
	}
}

func (g *Game) spawnFoods(count int) {
	for i := 0; i < count; i++ {
		for attempts := 0; attempts < 100; attempts++ {
			x := g.OffsetX + rand.Intn(g.CurrentSize)
			y := g.OffsetY + rand.Intn(g.CurrentSize)
			pos := Position{X: x, Y: y}

			occupied := false
			for _, snake := range g.Snakes {
				for _, bodyPos := range snake.Body {
					if bodyPos.X == x && bodyPos.Y == y {
						occupied = true
						break
					}
				}
				if occupied {
					break
				}
			}

			for _, food := range g.Foods {
				if food.Position.X == x && food.Position.Y == y {
					occupied = true
					break
				}
			}

			if !occupied {
				g.Foods = append(g.Foods, Food{
					Position: pos,
					Value:    1,
				})
				break
			}
		}
	}
}

func (g *Game) ChangeDirection(playerID int, dir Direction) {
	snake, exists := g.Snakes[playerID]
	if !exists || snake.IsDead {
		return
	}

	opposite := map[Direction]Direction{
		Up:    Down,
		Down:  Up,
		Left:  Right,
		Right: Left,
	}

	if opposite[snake.Direction] != dir {
		snake.Direction = dir
	}
}

func (g *Game) broadcastState() {
	timeLeft := int(MaxGameTime.Seconds() - time.Since(g.StartTime).Seconds())
	if timeLeft < 0 {
		timeLeft = 0
	}

	state := &GameState{
		Type:     "game_state",
		Snakes:   g.Snakes,
		Foods:    g.Foods,
		GridSize: g.GridSize,
		OffsetX:  g.OffsetX,
		OffsetY:  g.OffsetY,
		TimeLeft: timeLeft,
	}

	select {
	case g.Broadcast <- state:
	default:
	}
}
