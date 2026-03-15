package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"square-shooters/commands"
	"square-shooters/entities"
	"square-shooters/events"
	"square-shooters/utils"

	"github.com/gorilla/websocket"
	"github.com/joho/godotenv"
)

const worldHeight = 1000
const worldWidth = 1000

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	players := map[string]*entities.Player{}

	serverAddress := os.Getenv("SERVER_ADDRESS")
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)

		if err != nil {
			log.Println("Upgrading http request to websocket connection failed", err)
			return
		}

		defer conn.Close()

		var player *entities.Player
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {

					player.X = 0
					player.Y = 0
				} else {
					fmt.Println("Read error:", err)
				}
				break
			}
			var base commands.BaseCommand

			if err := json.Unmarshal(msg, &base); err != nil {
				fmt.Println("invalid input:", err)
				continue
			}

			switch base.Type {
			case commands.Move:

				var move commands.MoveCommand

				if err := json.Unmarshal(msg, &move); err != nil {
					fmt.Println("invalid input:", err)
					continue
				}

				player.X = utils.Clamp(player.X+move.DX, 0, worldWidth)
				player.Y = utils.Clamp(player.Y+move.DY, 0, worldHeight)

				fmt.Println(player.Username, "X:", player.X, player.Username, "Y:", player.Y)

				if err := conn.WriteJSON(events.MoveEvent{X: player.X, Y: player.Y, BaseEvent: events.BaseEvent{Type: "move"}}); err != nil {
					fmt.Println("Failed to send move event:", err)
					continue
				}
			case commands.Handshake:
				var handshake commands.HandshakeCommand

				if err := json.Unmarshal(msg, &handshake); err != nil {
					fmt.Println("invalid input:", err)
					continue
				}

				var ok bool
				player, ok = players[handshake.Username]

				if !ok {

					player = entities.NewPlayer(handshake.Username, handshake.Password)
					players[handshake.Username] = player
				}

				if err = conn.WriteJSON(events.HandshakeEvent{World: events.World{Height: worldHeight, Width: worldWidth}, BaseEvent: events.BaseEvent{Type: "handshake"}}); err != nil {
					fmt.Println("Failed to send handshake event:", err)
					continue
				}
			default:
				fmt.Println("Unknown command type:", base.Type)
			}
		}
	})

	fmt.Println("Listening on:", serverAddress)
	http.ListenAndServe(serverAddress, nil)
}
