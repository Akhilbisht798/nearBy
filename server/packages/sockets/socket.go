package sockets

import (
	"context"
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

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		<-ctx.Done()
	}()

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

// ResponseMessage represents a message sent from server to client
type ResponseMessage struct {
	Type    string `json:"type"`
	Message any    `json:"message"`
}

func socketEventHandler(conn *websocket.Conn, message []byte) {
	var msg MessageType
	err := json.Unmarshal(message, &msg)
	if err != nil {
		log.Println("Error decoding the message")
		return
	}
	switch msg.Type {
	case "Hello":
		fmt.Println("Message Type: Hello")
		fmt.Println(string(msg.Message))

		response := ResponseMessage{
			Type: "HelloResponse",
			Message: map[string]any{
				"status":   "success",
				"message":  "Hello from server!",
				"received": string(msg.Message),
			},
		}

		if err := conn.WriteJSON(response); err != nil {
			log.Println("write error: ", err)
			return
		}
	default:
		response := ResponseMessage{
			Type: "DefaultResponse",
			Message: map[string]any{
				"status":  "received",
				"message": "Message received by server",
			},
		}

		if err := conn.WriteJSON(response); err != nil {
			log.Println("write error: ", err)
			return
		}
	}
}
