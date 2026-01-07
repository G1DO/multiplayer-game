package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Player represents a player in the game
type Player struct {
	ID   string  `json:"id"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	conn *websocket.Conn
}

// GameState holds all players
type GameState struct {
	Players map[string]*Player
	mu      sync.RWMutex
}

// Message from client
type ClientMessage struct {
	Type string  `json:"type"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
}

// Message to client
type ServerMessage struct {
	Type    string             `json:"type"`
	Players map[string]*Player `json:"players"`
}

//upgrader to websocket from http
var upgrader = websocket.Upgrader{
	//check origin 34an lw anta 3aml sign in from bank acc msln w ft7t website m4 tmm
	//b3den ft7t el website el m4 tmm da , mmkn y3ml hoa req for websocket mn acc from bank
	CheckOrigin: func(r *http.Request) bool { return true },
}
// create empty hash table GameState
// All players will be stored here

var game = GameState{
	Players: make(map[string]*Player),
}
/*
Without mutex:
  Player A reads counter: 0
  Player B reads counter: 0
  Player A: counter = 1, ID = "player1"
  Player B: counter = 1, ID = "player1"  ← SAME ID! Bug!

With mutex:
  Player A locks, reads 0, writes 1, unlocks → "player1"
  Player B waits... then locks, reads 1, writes 2, unlocks → "player2"
*/
var playerCounter = 0
var counterMu sync.Mutex


func main() {
	// Serve static files (client)
	http.Handle("/", http.FileServer(http.Dir("../client")))

	// WebSocket endpoint
	http.HandleFunc("/ws", handleWebSocket)

	// Start broadcast loop
	go broadcastLoop()

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleWebSocket(w http.ResponseWriter ,r * http.Request){
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}

	//create new player 
	counterMu.Lock()
	playerCounter++;
	//new player get a id and name same as counter
	playerID := fmt.Sprintf("player %d", playerCounter)
	counterMu.Unlock()

	player := &Player{
		ID:   playerID,
		X:    400, // Start in center
		Y:    300,
		conn: conn,
	}

	// Add to game
	game.mu.Lock()
	game.Players[playerID] = player
	game.mu.Unlock()

	fmt.Printf("%s connected\n", playerID)

	// Handle disconnect
	defer func() {
		game.mu.Lock()
		delete(game.Players, playerID)
		game.mu.Unlock()
		conn.Close()
		fmt.Printf("%s disconnected\n", playerID)
	}()

	// Listen for messages
	for {
		var msg ClientMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
			break
		}

		if msg.Type == "move" {
			game.mu.Lock()
			player.X = msg.X
			player.Y = msg.Y
			game.mu.Unlock()
		}
	}


}
/*
##############################################
Lock()	Only ONE can access (read or write)
RLock()	Multiple can READ at same time
##############################################

Lock() - Exclusive (one at a time)
─────────────────────────────────
Time →
        A locks    A unlocks
           │          │
Thread A:  ████████████
Thread B:  ╳╳╳╳╳╳╳╳╳╳╳╳████████████
           waiting     now can go


RLock() - Shared reading (many at same time)
─────────────────────────────────────────────
Time →

Thread A:  ████████████  (RLock - reading)
Thread B:  ████████████  (RLock - reading)  ← Same time!
Thread C:  ████████████  (RLock - reading)
*/

func broadcastLoop() {
	//for 60 fps == 1/16 second == 16ms
	ticker := time.NewTicker(16 * time.Millisecond) // ~60 FPS
	defer ticker.Stop()
// after every tick == every 16ms we send state 
	for range ticker.C {
		game.mu.RLock()

		if len(game.Players) == 0 {
			game.mu.RUnlock()
			continue
		}

		// Build state snapshot
		msg := ServerMessage{
			Type:    "state",
			Players: game.Players,
		}

		// Send to all players
		for _, player := range game.Players {
			err := player.conn.WriteJSON(msg)
			if err != nil {
				log.Printf("Write error to %s: %v", player.ID, err)
			}
		}

		game.mu.RUnlock()
	}
}
