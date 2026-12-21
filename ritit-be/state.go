package main

import (
  "log"

  "github.com/gin-gonic/gin"
  "github.com/coder/websocket"
)

func handleWS (c *gin.Context) {

	conn, err := websocket.Accept(c.Writer, c.Request, nil)

	if err != nil {
		log.Printf("accept failed: %v", err)
		return 
	}

	// scheudles for when the function returns
	defer conn.CloseNow()

	ctx := conn.CloseRead(c.Request.Context())

	for {
		kind, msg, err := conn.Read(ctx)
		if err != nil {
			return
		}
		err = conn.Write(ctx, kind, msg)
		if err != nil {
			return
		}
	}

}
