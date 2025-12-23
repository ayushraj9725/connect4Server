package db

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
)

var conn *pgx.Conn

func Connect() {
	dbUrl := "postgresql://neondb_owner:npg_CTJRplvhB7H0@ep-winter-credit-a1pwb5lf-pooler.ap-southeast-1.aws.neon.tech/neondb?sslmode=require&channel_binding=require"
	if url := os.Getenv("DATABASE_URL"); url != "" {
		dbUrl = url
	}

	var err error
	conn, err = pgx.Connect(context.Background(), dbUrl)
	if err != nil {
		log.Printf("Unable to connect to database: %v\n", err)
		// For dev resilience, don't crash, just log. Setup might be slow.
		return
	}

	// Create table if not exists
	createTableQuery := `
    CREATE TABLE IF NOT EXISTS games (
        id VARCHAR(50) PRIMARY KEY,
        player1 VARCHAR(50),
        player2 VARCHAR(50),
        winner INT,
        played_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );
    `
	_, err = conn.Exec(context.Background(), createTableQuery)
	if err != nil {
		log.Printf("Failed to create table: %v", err)
	}

	log.Println("Connected to Postgres")
}

func SaveGame(id string, p1, p2 string, winner int) error {
	if conn == nil {
		return fmt.Errorf("no db connection")
	}

	_, err := conn.Exec(context.Background(),
		"INSERT INTO games (id, player1, player2, winner) VALUES ($1, $2, $3, $4)",
		id, p1, p2, winner)
	if err != nil {
		log.Printf("Failed to save game: %v", err)
		return err
	}
	return nil
}

func GetLeaderboard() ([]map[string]interface{}, error) {
	if conn == nil {
		return nil, fmt.Errorf("no db connection")
	}

	// Count wins for each player
	// A bit complex with p1/p2.
	// Winner=1 -> player1 won. Winner=2 -> player2 won.

	query := `
    SELECT player, COUNT(*) as wins FROM (
        SELECT player1 as player FROM games WHERE winner = 1
        UNION ALL
        SELECT player2 as player FROM games WHERE winner = 2
    ) as winners
    GROUP BY player
    ORDER BY wins DESC
    LIMIT 10
    `

	rows, err := conn.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := []map[string]interface{}{}
	for rows.Next() {
		var player string
		var wins int
		if err := rows.Scan(&player, &wins); err != nil {
			continue
		}
		results = append(results, map[string]interface{}{"username": player, "wins": wins})
	}
	return results, nil
}

func GetProfile(username string) (map[string]interface{}, error) {
	if conn == nil {
		return nil, fmt.Errorf("no db connection")
	}

	// Total games played
	var totalGames int
	err := conn.QueryRow(context.Background(), `
        SELECT COUNT(*) FROM games WHERE player1 = $1 OR player2 = $1
    `, username).Scan(&totalGames)
	if err != nil {
		log.Printf("Error counting games for %s: %v", username, err)
		return nil, err
	}

	// Wins
	// If winner=1 and player1=username OR winner=2 and player2=username
	var wins int
	err = conn.QueryRow(context.Background(), `
        SELECT COUNT(*) FROM games 
        WHERE (player1 = $1 AND winner = 1) OR (player2 = $1 AND winner = 2)
    `, username).Scan(&wins)
	if err != nil {
		log.Printf("Error counting wins for %s: %v", username, err)
		return nil, err
	}

	return map[string]interface{}{
		"username": username,
		"games":    totalGames,
		"wins":     wins,
	}, nil
}
