package websocket

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var clients = make(map[*websocket.Conn]bool)

var broadcast = make(chan string)

func HandleWebSocket(c *gin.Context) {

	conn, err := upgrader.Upgrade(
		c.Writer,
		c.Request,
		nil,
	)

	if err != nil {
		return
	}

	clients[conn] = true

	for {

		_, msg, err := conn.ReadMessage()

		if err != nil {

			delete(clients, conn)

			conn.Close()

			return
		}

		broadcast <- string(msg)
	}
}

func StartBroadcast() {

	for {

		message := <-broadcast

		for client := range clients {

			client.WriteMessage(
				websocket.TextMessage,
				[]byte(message),
			)
		}
	}
}
