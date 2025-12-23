package main

import (
	"encoding/json"
	"log"
	"net/http"

	"connect4-server/db"
	"connect4-server/game"
)

func main() {
	log.Println("Starting Connect 4 Server...")

	// Initialize DB
	db.Connect()

	// Initialize Game Manager
	manager := game.NewManager()
	go manager.Run()

	// Serve Frontend (Optional, but good for dev if we build to dist)
	// fs := http.FileServer(http.Dir("../client/dist"))
	// http.Handle("/", fs)

	// Http Routes
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		game.ServeWs(manager, w, r)
	})

	http.HandleFunc("/api/leaderboard", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		leaderboard, err := db.GetLeaderboard()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(leaderboard)
	})

	http.HandleFunc("/api/profile", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")

		username := r.URL.Query().Get("username")
		if username == "" {
			http.Error(w, "Username required", http.StatusBadRequest)
			return
		}

		profile, err := db.GetProfile(username)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(profile)
	})

	log.Println("Server processing...")
	log.Println("Server started on :8082")
	if err := http.ListenAndServe(":8082", nil); err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}
