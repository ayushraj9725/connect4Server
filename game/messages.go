package game

// Incoming messages from Client
type Message struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
	// Payload parsing depends on Type.
	// Simplified: client sends flattened JSON or we parse raw json.RawMessage
}

type MsgJoin struct {
	Username string `json:"username"`
}

type MsgMove struct {
	Column int `json:"column"`
}

// Outgoing messages to Client
type MsgGameState struct {
	Type   string          `json:"type"` // "gamestate"
	Board  [Rows][Cols]int `json:"board"`
	Turn   int             `json:"turn"`   // 1 or 2
	YouAre int             `json:"youAre"` // 1 or 2
	Status string          `json:"status"` // "waiting", "playing", "finished"
	Winner int             `json:"winner,omitempty"`
}

type MsgError struct {
	Type    string `json:"type"` // "error"
	Message string `json:"message"`
}

type MsgMatchFound struct {
	Type     string `json:"type"` // "match_found"
	Opponent string `json:"opponent"`
}
