package sockets

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/Akhilbisht798/nearbyMaps/packages/redis"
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
		socketEventHandler(conn, message)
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
	case "UpdateLocation":
		var locationData struct {
			UserID    string  `json:"userId"`
			Latitude  float64 `json:"lat"`
			Longitude float64 `json:"lng"`
		}

		if err := json.Unmarshal(msg.Message, &locationData); err != nil {
			log.Println("Error decoding location data:", err)
			return
		}
		fmt.Println("User added: ", locationData.UserID)

		// Store user location in Redis
		if err := redis.AddUserLocation(locationData.UserID, locationData.Latitude, locationData.Longitude); err != nil {
			log.Println("Error adding user location:", err)
			conn.WriteJSON(ResponseMessage{
				Type:    "LocationUpdateError",
				Message: map[string]any{"error": err.Error()},
			})
			return
		}

		conn.WriteJSON(ResponseMessage{
			Type: "LocationUpdated",
			Message: map[string]any{
				"status": "success",
				"userId": locationData.UserID,
			},
		})
	case "FindNearby":
		var query struct {
			Latitude  float64 `json:"lat"`
			Longitude float64 `json:"lng"`
			Radius    float64 `json:"radius"` // in meters
		}

		if err := json.Unmarshal(msg.Message, &query); err != nil {
			log.Println("Error decoding query:", err)
			return
		}

		// Default radius if not provided
		if query.Radius == 0 {
			query.Radius = 1000 // 1km default
		}

		// Find nearby users
		nearbyUsers, err := redis.GetUsersNearby(query.Latitude, query.Longitude, query.Radius)
		if err != nil {
			log.Println("Error finding nearby users:", err)
			conn.WriteJSON(ResponseMessage{
				Type:    "NearbyUsersError",
				Message: map[string]any{"error": err.Error()},
			})
			return
		}

		// Format response
		users := make([]map[string]any, len(nearbyUsers))
		for i, user := range nearbyUsers {
			users[i] = map[string]any{
				"userId":   user.Name,
				"distance": user.Dist, // distance in meters
				"lat":      user.Latitude,
				"lng":      user.Longitude,
			}
		}

		conn.WriteJSON(ResponseMessage{
			Type: "NearbyUsers",
			Message: map[string]any{
				"users": users,
				"count": len(users),
			},
		})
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
