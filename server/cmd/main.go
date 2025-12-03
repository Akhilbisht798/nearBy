package main

import (
	"fmt"
	"net/http"

	"github.com/Akhilbisht798/nearbyMaps/packages/handlers"
	"github.com/Akhilbisht798/nearbyMaps/packages/sockets"
)

func main() {
	fmt.Println("Running Server")
	http.HandleFunc("/", handlers.RootHandler)
	http.HandleFunc("/ws", sockets.HandleWebsocket)

	http.ListenAndServe(":8080", nil)
}
