package game

import (
	"fmt"
	"log"
	"sync"
	"time"

	"connect4-server/db"
)

type QueueItem struct {
	Client   *Client
	JoinedAt time.Time
}

type Manager struct {
	clients     map[*Client]bool
	activeGames map[string]*Game  // GameID -> Game
	playerGame  map[string]string // Username -> GameID (for reconnection)

	register   chan *Client
	unregister chan *Client

	// Commands from players
	commands chan Command

	// Matchmaking
	queue      []QueueItem
	queueMutex sync.Mutex
}

type Command struct {
	Client  *Client
	Type    string
	Payload interface{} // map[string]interface{} from JSON decoding
}

func NewManager() *Manager {
	return &Manager{
		clients:     make(map[*Client]bool),
		activeGames: make(map[string]*Game),
		playerGame:  make(map[string]string),
		register:    make(chan *Client),
		unregister:  make(chan *Client),
		commands:    make(chan Command),
		queue:       make([]QueueItem, 0),
	}
}

func (m *Manager) Run() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case client := <-m.register:
			m.clients[client] = true
			log.Printf("Client connected: %v", client.conn.RemoteAddr())

		case client := <-m.unregister:
			if _, ok := m.clients[client]; ok {
				delete(m.clients, client)
				m.handleDisconnect(client)
			}

		case cmd := <-m.commands:
			m.handleCommand(cmd)

		case <-ticker.C:
			m.checkQueue()
		}
	}
}

func (m *Manager) handleDisconnect(client *Client) {
	// If in queue, remove
	m.queueMutex.Lock()
	for i, item := range m.queue {
		if item.Client == client {
			// Remove from queue
			m.queue = append(m.queue[:i], m.queue[i+1:]...)
			break
		}
	}
	m.queueMutex.Unlock()

	// If in game, game logic handles it (timeout etc)
	// For now, if game is active, we just leave it.
	// Reconnection is handled when they join back with same username.
}

func (m *Manager) handleCommand(cmd Command) {
	log.Printf("Received command: %s", cmd.Type)
	switch cmd.Type {
	case "join":
		raw, ok := cmd.Payload.(map[string]interface{})
		if !ok {
			log.Println("Join: Payload not a map")
			return
		}

		log.Printf("Join raw payload: %+v", raw)

		// The client sends { "type": "join", "payload": { "username": ... } }
		// So we need to look into "payload"
		payload, ok := raw["payload"].(map[string]interface{})
		if !ok {
			log.Println("Join: 'payload' field missing or not a map")
			// Try extracting username directly (fallback for old client?)
			username, _ := raw["username"].(string)
			if username != "" {
				log.Printf("Found username at top level: %s", username)
				cmd.Client.Username = username
				m.handleJoin(cmd.Client, username)
			}
			return
		}

		username, _ := payload["username"].(string)
		if username == "" {
			log.Println("Join: Username empty")
			return
		}

		log.Printf("Player joining: %s", username)
		cmd.Client.Username = username
		m.handleJoin(cmd.Client, username)

	case "move":
		raw, ok := cmd.Payload.(map[string]interface{})
		if !ok {
			return
		}

		payload, ok := raw["payload"].(map[string]interface{})
		if !ok {
			return
		}

		colFloat, _ := payload["column"].(float64) // JSON numbers are floats
		col := int(colFloat)
		m.handleMove(cmd.Client, col)
	}
}

func (m *Manager) handleJoin(client *Client, username string) {
	// Check reconnection
	if gameID, ok := m.playerGame[username]; ok {
		if g, exists := m.activeGames[gameID]; exists {
			// If game is finished, don't reconnect, treat as new join
			if g.Status == "finished" {
				log.Printf("Player %s leaving finished game %s to start new one", username, g.ID)
				delete(m.playerGame, username)
				// Optional: if both players left, delete from activeGames?
			} else {
				// Reconnect
				log.Printf("Player %s reconnecting to game %s", username, g.ID)
				if g.Player1 != nil && g.Player1.Username == username {
					g.Player1 = client
				} else if g.Player2 != nil && g.Player2.Username == username {
					g.Player2 = client
				}

				// Send current state
				m.sendState(g, client)
				return
			}
		}
	}

	// New Join -> Add to Queue
	m.queueMutex.Lock()
	m.queue = append(m.queue, QueueItem{Client: client, JoinedAt: time.Now()})
	m.queueMutex.Unlock()

	// Notify "waiting"
	client.SendJSON(map[string]interface{}{"type": "status", "status": "waiting_for_opponent"})
}

func (m *Manager) checkQueue() {
	m.queueMutex.Lock()
	defer m.queueMutex.Unlock()

	// Match players
	for len(m.queue) >= 2 {
		p1 := m.queue[0]
		p2 := m.queue[1]
		m.queue = m.queue[2:]
		m.startGame(p1.Client, p2.Client, false)
	}

	// Check timeouts for Bots
	remaining := []QueueItem{}
	for _, item := range m.queue {
		if time.Since(item.JoinedAt) > 10*time.Second {
			// Start bot game
			m.startGame(item.Client, nil, true)
		} else {
			remaining = append(remaining, item)
		}
	}
	m.queue = remaining
}

func (m *Manager) startGame(p1 *Client, p2 *Client, isBot bool) {
	gameID := fmt.Sprintf("game_%d", time.Now().UnixNano())
	g := NewGame(gameID, p1, p2, isBot)

	m.activeGames[gameID] = g
	m.playerGame[p1.Username] = gameID
	if !isBot && p2 != nil {
		m.playerGame[p2.Username] = gameID
	}

	log.Printf("Starting game %s (Bot: %v)", gameID, isBot)

	// Notify match found
	p1.SendJSON(map[string]interface{}{"type": "match_found", "opponent": func() string {
		if isBot {
			return "Bot"
		}
		return p2.Username
	}()})
	if !isBot {
		p2.SendJSON(map[string]interface{}{"type": "match_found", "opponent": p1.Username})
	}

	m.broadcastState(g)
}

func (m *Manager) handleMove(client *Client, col int) {
	gameID, ok := m.playerGame[client.Username]
	if !ok {
		return
	}
	g := m.activeGames[gameID]

	// Identify player ID
	pID := 0
	if g.Player1 == client {
		pID = Player1
	} else if g.Player2 == client {
		pID = Player2
	} else {
		return
	}

	if _, _, err := g.MakeMove(pID, col); err != nil {
		client.SendJSON(map[string]interface{}{"type": "error", "message": err.Error()})
		return
	}

	m.broadcastState(g)

	if g.Status == "finished" {
		m.endGame(g)
		return
	}

	// Bot move
	if g.IsBotGame && g.Turn == Player2 {
		go func() {
			bot := NewBot(g)
			move := bot.GetMove()
			g.MakeMove(Player2, move)
			m.broadcastState(g)
			if g.Status == "finished" {
				m.endGame(g)
			}
		}()
	}
}

func (m *Manager) broadcastState(g *Game) {
	state := map[string]interface{}{
		"type":   "gamestate",
		"board":  g.Board,
		"turn":   g.Turn,
		"status": g.Status,
		"winner": g.Winner,
	}

	// Customize for p1
	state["youAre"] = Player1
	if g.Player1 != nil {
		g.Player1.SendJSON(state)
	}

	// Customize for p2
	state["youAre"] = Player2
	if g.Player2 != nil {
		g.Player2.SendJSON(state)
	}
}

func (m *Manager) sendState(g *Game, client *Client) {
	pID := 0
	if g.Player1 != nil && g.Player1.Username == client.Username {
		pID = Player1
	}
	if g.Player2 != nil && g.Player2.Username == client.Username {
		pID = Player2
	}

	client.SendJSON(map[string]interface{}{
		"type":   "gamestate",
		"board":  g.Board,
		"turn":   g.Turn,
		"status": g.Status,
		"winner": g.Winner,
		"youAre": pID,
	})
}

func (m *Manager) endGame(g *Game) {
	log.Printf("Game %s ended. Winner: %d", g.ID, g.Winner)

	p1Name := ""
	if g.Player1 != nil {
		p1Name = g.Player1.Username
	}
	p2Name := ""
	if g.Player2 != nil {
		p2Name = g.Player2.Username
	}
	// If bot game, p2 is bot?
	if g.IsBotGame {
		p2Name = "Bot"
	}

	// Save game to DB
	if err := db.SaveGame(g.ID, p1Name, p2Name, g.Winner); err != nil {
		log.Printf("Error saving game: %v", err)
	}

	// Clean up active tracking after short delay or keep for view?
	// Requirements say "Store completed games persistently".
	// We can keep in memory for a bit?
}
