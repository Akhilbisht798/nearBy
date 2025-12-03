package sockets

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func HandleWebsocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("websocket upgrade error: ", err)
		return
	}
	defer conn.Close()

	log.Println("client connected")
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			log.Println("read error: ", err)
			break
		}

		// log.Printf("recived: %s\n", message)

		// if err := conn.WriteMessage(messageType, message); err != nil {
		// 	log.Println("write error: ", err)
		// 	break
		// }
		go socketEventHandler(conn, message)
	}
	log.Println("Client disconnected")
}

type MessageType struct {
	Type    string
	Message json.RawMessage
}

func socketEventHandler(conn *websocket.Conn, message []byte) {
	var msg MessageType
	err := json.Unmarshal(message, &msg)
	if err != nil {
		log.Println("Error decoding the message")
		return
	}
	conn.WriteJSON("Hello! From server")
	fmt.Println(string(msg.Message))
}
