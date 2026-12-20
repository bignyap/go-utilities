package main

import (
	"log"
	"net/http"
	"time"

	"github.com/bignyap/go-utilities/logger"
	"github.com/bignyap/go-utilities/websocket"
)

func main() {
	appLog := logger.GetGlobalLogger()
	hub := websocket.NewHub(appLog)
	go hub.Run()

	wsCfg := websocket.DefaultConfig()

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Upgrade(w, r, wsCfg, websocket.AllowAllOrigins())
		if err != nil {
			return
		}

		client := websocket.NewClient("client-1", "user-1", "tenant-1", conn, hub, appLog, wsCfg,
			websocket.WithMessageHandler(func(c *websocket.Client, msg []byte) {
				hub.SendToUser(c.UserID, msg)
			}),
		)
		hub.Register(client)
		client.Start()
	})

	log.Println("WebSocket server listening on :8080/ws")
	srv := &http.Server{Addr: ":8080", ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
