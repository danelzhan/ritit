package main

import (
  "log"
  "encoding/json"
  "context"

  "github.com/gin-gonic/gin"
  "github.com/coder/websocket"
)

func handleWS (c *gin.Context) {

	conn, err := websocket.Accept(c.Writer, c.Request, &websocket.AcceptOptions {
		OriginPatterns: []string{"localhost:3000"},
	})

	if err != nil {
		log.Printf("accept failed: %v", err)
		return 
	}

	// scheudles for when the function returns
	defer conn.CloseNow()

	ctx := context.Background()

	for {
		kind, data, err := conn.Read(ctx)
		if err != nil {
			log.Printf("read failed: %v", err)
			return
		}

		log.Printf("received: %s", data)

		var state State
    	if err := json.Unmarshal(data, &state); err != nil {
			log.Printf("json parse failed")
			return
		}
		
		data, err = json.Marshal(state)
		if err != nil {
			log.Printf("json write failed")
			return
		}
		err = conn.Write(ctx, kind, data)
		if err != nil {
			log.Printf("write failed")
			return
		}
	}

}
