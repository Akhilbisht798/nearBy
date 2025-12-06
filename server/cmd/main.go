package main

import (
	"log"
	"net/http"

	"github.com/Akhilbisht798/nearbyMaps/packages/handlers"
	"github.com/Akhilbisht798/nearbyMaps/packages/redis"
	"github.com/Akhilbisht798/nearbyMaps/packages/sockets"
)

func main() {
	if err := redis.InitRedis("localhost:6379"); err != nil {
		log.Fatal("Failded to initalize Redis: ", err)
	}
	http.HandleFunc("/", handlers.RootHandler)
	http.HandleFunc("/ws", sockets.HandleWebsocket)

	log.Println("server started in port: 8080")
	http.ListenAndServe(":8080", nil)
}
